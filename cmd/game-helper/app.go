// Package main contains the core application logic and entry point.
package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image/jpeg"
	"github.com/BrightGir/game-ai-helper/internal/ai"
	"github.com/BrightGir/game-ai-helper/internal/ai/geminilive"
	"github.com/BrightGir/game-ai-helper/internal/alerts"
	"github.com/BrightGir/game-ai-helper/internal/config"
	"github.com/BrightGir/game-ai-helper/internal/review"
	"github.com/BrightGir/game-ai-helper/internal/state"
	"github.com/BrightGir/game-ai-helper/internal/ui"
	"github.com/kbinani/screenshot"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"time"
)

// App is the main application, coordinates the work of all components.
type App struct {
	cfg            *config.Config // Application configuration
	aiProvider     ai.Client      // AI client for LLM interaction
	promptBuilder  PromptBuilder  // Interface for building prompts
	store          *state.Store   // Thread-safe game state storage
	gsiHandler     http.Handler   // HTTP handler for Dota 2 GSI
	server         *http.Server   // HTTP server for GSI data
	overlay        *ui.Overlay    // Graphical overlay (Raylib)
	promptChan     chan string    // Channel for prompts waiting for AI processing
	adviceChan     chan string    // Channel for AI advice waiting for UI display
	userPromptChan chan string    // Channel for user questions
}

// PromptBuilder interface for generating prompts.
type PromptBuilder interface {
	// Build constructs a prompt based on the current context and question.
	Build(ctx context.Context, question string) (string, error)
}

// NewApp creates and initializes a new App instance.
func NewApp(cfg *config.Config, store *state.Store, client ai.Client, pb PromptBuilder, handler http.Handler, overlay *ui.Overlay, userPromptChan chan string) *App {
	return &App{
		cfg:           cfg,
		aiProvider:    client,
		promptBuilder: pb,
		gsiHandler:    handler,
		store:         store,
		server: &http.Server{
			Addr:    ":" + strconv.Itoa(cfg.GsiPort),
			Handler: handler,
		},
		overlay:        overlay,
		userPromptChan: userPromptChan,
		promptChan:     make(chan string, 1),
		adviceChan:     make(chan string, 1),
	}
}

// runServer starts the HTTP server to receive GSI data from Dota 2.
func (a *App) runServer(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()

	// Launch a goroutine for graceful server shutdown when context is cancelled
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		a.server.Shutdown(shutdownCtx)
	}()

	log.Printf("[Server] GSI listener started on %s", a.server.Addr)
	// Start listening for incoming GSI requests
	if err := a.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("[Server] Fatal error: %v", err)
	}
	log.Println("[Server] Stopped")
}

// run initializes and starts all application components.
func (a *App) run() {
	// Setup interrupt signal handling (Ctrl+C) for graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	var wg sync.WaitGroup
	defer stop()

	// 1. Start prompt handler (manages timers and user question queue)
	wg.Add(1)
	go a.runPromptHandler(ctx, &wg, time.Duration(a.cfg.SilenceDurationSeconds)*time.Second, time.Duration(a.cfg.RequestIntervalSeconds)*time.Second)

	// 2. Start AI worker (processes prompts from queue and calls LLM)
	wg.Add(1)
	go a.runAIWorker(ctx, &wg, 500*time.Millisecond, 3)

	// 3. Start advice consumer (receives AI responses and updates overlay)
	wg.Add(1)
	go a.runAdviceConsumer(&wg)

	// 4. Start GSI server (receives real-time data from Dota 2)
	wg.Add(1)
	go a.runServer(ctx, &wg)

	// 5. Start deterministic alerts worker (map timers & hero reminders)
	wg.Add(1)
	go a.runAlertsWorker(ctx, &wg)

	// 6. Start live screen vision worker in parallel with Gemini 4 Live
	if apiKey := os.Getenv("API_KEY"); apiKey != "" {
		liveAdapter, ok := a.aiProvider.(*geminilive.Adapter)
		if !ok {
			liveAdapter = geminilive.NewAdapter(apiKey, "gemini-4-live")
		}
		liveAdapter.SetAudioHandler(alerts.PlayPCM24k)
		wg.Add(1)
		go a.runLiveVisionWorker(ctx, &wg, liveAdapter)
	}

	// Goroutine to signal overlay to quit when the application terminates
	go func() {
		<-ctx.Done()
		wg.Wait()
		if a.overlay != nil {
			a.overlay.Quit()
		}
	}()

	// Start the main overlay rendering cycle (blocking call)
	a.overlay.Run()
}

// runAlertsWorker evaluates deterministic map timers and hero alerts every second.
func (a *App) runAlertsWorker(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()
	defer func() { _ = recover() }()
	engine := alerts.NewEngine()
	tracker := review.NewTracker()
	matchStore := review.NewMatchStore("storage/matches")
	if a.overlay != nil {
		a.overlay.OnRoshan = func() {
			clock := a.store.Get().Game.Map.ClockTime
			engine.StartRoshanTimer(clock)
			alerts.PlaySound("assets/audio/roshan.wav")
			select {
			case a.adviceChan <- "[TIMER] Roshan marcado! Respawn entre 8m e 11m.":
			default:
			}
		}
		a.overlay.OnMute = func() {
			alerts.ToggleMute()
		}
	}
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			gs := a.store.Get()
			for _, al := range engine.Evaluate(gs.Game) {
				if al.Sound != "" {
					alerts.PlaySound(al.Sound)
					continue
				}
				select {
				case a.adviceChan <- al.Message:
				default:
				}
			}
			if summary, ok := tracker.Update(gs.Game); ok {
				_ = matchStore.SaveSummary(gs.Game.Map.MatchID, gs.Game.Hero.Name, summary)
				select {
				case a.adviceChan <- summary:
				default:
				}
				// Queue AI Post-Match Coach Review (ROSHIQ style)
				reviewPrompt := summary + "\nDê uma revisão pós-jogo curta em português: 1) Nota de 0 a 100, 2) Principal erro a evitar, 3) Ponto positivo, 4) 1 meta para a próxima partida."
				select {
				case a.promptChan <- reviewPrompt:
				default:
				}
			}
		}
	}
}

// runLiveVisionWorker periodically captures the screen and streams JPEG frames to Gemini Live.
func (a *App) runLiveVisionWorker(ctx context.Context, wg *sync.WaitGroup, live *geminilive.Adapter) {
	defer wg.Done()
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()
	frameCount := 0

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			gs := a.store.Get()
			state := gs.Game.Map.GameState
			if (state != "DOTA_GAMERULES_STATE_GAME_IN_PROGRESS" && state != "DOTA_GAMERULES_STATE_HERO_SELECTION" && state != "DOTA_GAMERULES_STATE_STRATEGY_TIME") || !ui.IsDotaForeground() {
				continue
			}
			bounds, ok := ui.ForegroundRect()
			if !ok {
				bounds = screenshot.GetDisplayBounds(0)
			}
			img, err := screenshot.CaptureRect(bounds)
			if err != nil {
				continue
			}
			var buf bytes.Buffer
			if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 60}); err != nil {
				continue
			}
			if err := live.SendScreenFrame(buf.Bytes()); err != nil {
				log.Printf("[GeminiLive] SendScreenFrame error: %v", err)
			}

			teamSide := "Radiant (Esquerda) | Inimigo: Dire (Direita)"
			if gs.Game.Player.TeamName == "dire" {
				teamSide = "Dire (Direita) | Inimigo: Radiant (Esquerda)"
			}

			frameCount++
			if state == "DOTA_GAMERULES_STATE_HERO_SELECTION" && frameCount%10 == 0 && a.overlay != nil {
				go func() {
					qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
					defer cancel()
					draftPrompt := fmt.Sprintf("Meu time: %s. Você está vendo a tela de Draft do Dota 2. Quais são os 2 melhores counter-picks contra o time inimigo ou sinergias com meu time? Responda em 1 frase curta em português.", teamSide)
					if tip, err := live.Ask(qCtx, "", draftPrompt); err == nil && tip != "" {
						select {
						case a.adviceChan <- "[DRAFT] " + tip:
						default:
						}
					}
				}()
				continue
			}
			if state == "DOTA_GAMERULES_STATE_STRATEGY_TIME" && frameCount%10 == 0 && a.overlay != nil {
				go func() {
					qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
					defer cancel()
					stratPrompt := fmt.Sprintf("Meu time: %s | Meu herói: %s. Estamos no Tempo de Estratégia (600g). Quais itens iniciais comprar agora contra o time inimigo? Responda em 1 frase curta em português.", teamSide, gs.Game.Hero.Name)
					if tip, err := live.Ask(qCtx, "", stratPrompt); err == nil && tip != "" {
						select {
						case a.adviceChan <- "[INÍCIO] " + tip:
						default:
						}
					}
				}()
				continue
			}
			if state == "DOTA_GAMERULES_STATE_GAME_IN_PROGRESS" && frameCount%8 == 0 && a.overlay != nil {
				matchID := gs.Game.Map.MatchID
				heroName := gs.Game.Hero.Name
				go func() {
					qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
					defer cancel()
					var itemsList, abilList []string
					for _, it := range gs.Game.Items {
						if it.Name != "" && it.Name != "empty" {
							itemsList = append(itemsList, it.Name)
						}
					}
					for _, ab := range gs.Game.Abilities {
						if ab.Name != "" && ab.Level > 0 {
							abilList = append(abilList, fmt.Sprintf("%s(Lvl%d,CD:%ds)", ab.Name, ab.Level, ab.Cooldown))
						}
					}
					gsiInfo := fmt.Sprintf("Meu time: %s | Meu herói: %s (Lvl %d) | Ouro: %dg | K/D/A: %d/%d/%d | Tempo: %02d:%02d | Itens: [%s] | Habilidades: [%s].",
						teamSide, gs.Game.Hero.Name, gs.Game.Hero.Level, gs.Game.Player.Gold,
						gs.Game.Player.Kills, gs.Game.Player.Deaths, gs.Game.Player.Assists,
						gs.Game.Map.ClockTime/60, gs.Game.Map.ClockTime%60,
						strings.Join(itemsList, ", "), strings.Join(abilList, ", "))
					ragPrompt := gsiInfo + " Você é um coach Immortal de Dota 2. Analise a tela (minimapa, vida/mana, posicionamento, ouro). " +
						"REGRA: Só fale se houver algo REALMENTE importante agora. Se não houver perigo nem oportunidade clara, responda APENAS: OK. " +
						"Caso contrário, comece com UMA tag: [RECUAR], [GANK], [ATACAR <herói>], [ALIADO SOB ATAQUE] ou [ITEM <nome>] e explique em 1 frase curta e direta."
					if a.promptBuilder != nil {
						if built, err := a.promptBuilder.Build(qCtx, ragPrompt); err == nil && built != "" {
							ragPrompt = built + "\n\nResponda OBRIGATORIAMENTE em Português do Brasil (ou apenas OK)."
						}
					}
					if summary, err := live.Ask(qCtx, "", ragPrompt); err != nil {
						log.Printf("[GeminiLive] Ask error: %v", err)
					} else if summary != "" && strings.TrimSpace(strings.ToUpper(summary)) != "OK" {
						a.overlay.SetGameContext(summary)
						_ = review.NewMatchStore("storage/matches").AppendVisualContext(matchID, heroName, summary)
						if strings.Contains(summary, "[RECUAR]") || strings.Contains(summary, "[GANK]") ||
							strings.Contains(summary, "[ATACAR") || strings.Contains(summary, "[ALIADO") ||
							strings.Contains(summary, "[ITEM") {
							go alerts.SpeakText(summary)
							select {
							case a.adviceChan <- summary:
							default:
							}
						}
					}
				}()
			}
		}
	}
}
