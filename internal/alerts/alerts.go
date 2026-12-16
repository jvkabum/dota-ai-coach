package alerts

import (
	"fmt"
	"strings"

	"github.com/BrightGir/game-ai-helper/internal/dota"
)

// Alert represents a deterministic in-game reminder or warning.
type Alert struct {
	ID      string
	Message string
	Sound   string
}

// Engine evaluates Dota 2 GSI state and emits rate-limited alerts.
type Engine struct {
	lastMatchID   string
	lastFired     map[string]int
	roshanKilledAt int // -1 when inactive
}

// NewEngine creates a new alert evaluation engine.
func NewEngine() *Engine {
	return &Engine{
		lastFired:      make(map[string]int),
		roshanKilledAt: -1,
	}
}

// StartRoshanTimer records when Roshan was killed to track its 8-11 min respawn window.
func (e *Engine) StartRoshanTimer(clockTime int) {
	e.roshanKilledAt = clockTime
}

// Evaluate inspects the current GameState and returns any newly triggered alerts.
func (e *Engine) Evaluate(gs dota.GameState) []Alert {
	if gs.Map.MatchID != "" && gs.Map.MatchID != e.lastMatchID {
		e.lastMatchID = gs.Map.MatchID
		e.lastFired = make(map[string]int)
		e.roshanKilledAt = -1
	}

	if gs.Map.GameState != "DOTA_GAMERULES_STATE_GAME_IN_PROGRESS" {
		return nil
	}

	clock := gs.Map.ClockTime
	if clock < 0 {
		return nil
	}

	var out []Alert

	// 1. Map Timers (3-second window so a 1s polling jitter never misses)
	if sec := clock % 60; sec >= 45 && sec <= 48 && e.canFire("stack", clock, 15) {
		out = append(out, Alert{
			ID:      "stack",
			Message: "[TIMER] Janela de Stack (:53-:55)! Puxe os neutros do mato",
			Sound:   "assets/audio/stack.wav",
		})
	}

	if rem := clock % 120; clock >= 100 && rem >= 100 && rem <= 103 && e.canFire("power_rune", clock, 15) {
		out = append(out, Alert{
			ID:      "power_rune",
			Message: "[TIMER] Runa de Poder em 15s (Rio Top ou Bot)!",
			Sound:   "assets/audio/power.wav",
		})
	}

	if sec := clock % 60; clock <= 600 && sec >= 15 && sec <= 18 && isSupport(gs) && e.canFire("pull", clock, 15) {
		out = append(out, Alert{
			ID:      "pull",
			Message: "[TIMER] Janela de Pull (:15)! Puxe o camp pequeno da lane",
			Sound:   "assets/audio/pull.wav",
		})
	}

	if rem := clock % 180; clock >= 160 && rem >= 160 && rem <= 163 && e.canFire("bounty_rune", clock, 15) {
		out = append(out, Alert{
			ID:      "bounty_rune",
			Message: "[TIMER] Runa de Ouro em 15s (Mato Top e Mato Bot)!",
			Sound:   "assets/audio/bounty.wav",
		})
	}

	if rem := clock % 180; clock >= 160 && rem >= 170 && rem <= 173 && e.canFire("lotus", clock, 15) {
		out = append(out, Alert{
			ID:      "lotus",
			Message: "[TIMER] Lotus Pool em 15s (Safe/Offlane Top e Bot)!",
			Sound:   "assets/audio/lotus.wav",
		})
	}

	if rem := clock % 420; clock >= 400 && rem >= 400 && rem <= 403 && e.canFire("wisdom_rune", clock, 15) {
		out = append(out, Alert{
			ID:      "wisdom_rune",
			Message: "[TIMER] Runa de XP em 20s (Mato Top e Mato Bot)!",
			Sound:   "assets/audio/exprune.wav",
		})
	}

	if e.roshanKilledAt >= 0 {
		elapsed := clock - e.roshanKilledAt
		if elapsed == 480 && e.canFire("roshan_min", clock, 30) {
			out = append(out, Alert{
				ID:      "roshan_min",
				Message: "[TIMER] Roshan pode nascer a partir de agora (8m)!",
				Sound:   "assets/audio/roshan.wav",
			})
		} else if elapsed >= 660 && e.canFire("roshan_max", clock, 30) {
			out = append(out, Alert{
				ID:      "roshan_max",
				Message: "[TIMER] Roshan 100% vivo (11m)!",
				Sound:   "assets/audio/roshan.wav",
			})
			e.roshanKilledAt = -1
		}
	}

	if clock >= 1185 && clock <= 1188 && e.canFire("tormentor", clock, 30) {
		out = append(out, Alert{
			ID:      "tormentor",
			Message: "[TIMER] Tormentor nasce em 15s (20:00)!",
			Sound:   "assets/audio/tormentor.wav",
		})
	}

	// 2. Hero Alerts (45s cooldown)
	if gs.Hero.Alive && clock > 60 {
		if !hasTP(gs.Items) && e.canFire("no_tp", clock, 45) {
			out = append(out, Alert{
				ID:      "no_tp",
				Message: "[ALERTA] Você está sem Town Portal Scroll (TP)!",
			})
		}

		if hasStashItems(gs.Items) && e.canFire("stash_items", clock, 45) {
			out = append(out, Alert{
				ID:      "stash_items",
				Message: fmt.Sprintf("[ALERTA] Você tem itens esquecidos no Stash (%s)!", gs.Hero.Name),
			})
		}

		if runeName := bottleRune(gs.Items); runeName != "" && e.canFire("bottle_rune", clock, 30) {
			out = append(out, Alert{
				ID:      "bottle_rune",
				Message: fmt.Sprintf("[ALERTA] Runa na Bottle (%s) pronta para uso!", runeName),
			})
		}

		if clock >= 1200 && gs.Hero.BuybackCost > 0 && gs.Player.Gold < gs.Hero.BuybackCost && e.canFire("no_buyback_gold", clock, 60) {
			missing := gs.Hero.BuybackCost - gs.Player.Gold
			out = append(out, Alert{
				ID:      "no_buyback_gold",
				Message: fmt.Sprintf("[ALERTA] Sem ouro para Buyback (faltam %dg)!", missing),
			})
		}

		if clock >= 300 && clock <= 1200 && !isSupport(gs) {
			expectedLH := (clock / 60) * 4
			if gs.Player.LastHits < expectedLH && e.canFire("low_lasthits", clock, 120) {
				out = append(out, Alert{
					ID:      "low_lasthits",
					Message: fmt.Sprintf("[ALERTA] Farm abaixo do ritmo (%d LH aos %dm; meta ~%d)!", gs.Player.LastHits, clock/60, expectedLH),
				})
			}
		}

		if clock > 300 && gs.Player.Gold >= 2200 && e.canFire("high_gold", clock, 90) {
			out = append(out, Alert{
				ID:      "high_gold",
				Message: fmt.Sprintf("[OURO] Você está com %dg acumulado — compre seu próximo item!", gs.Player.Gold),
			})
		}
	}

	if clock > 180 && gs.Map.WardPurchaseCooldown == 0 && e.canFire("ward_stock", clock, 120) {
		out = append(out, Alert{
			ID:      "ward_stock",
			Message: "[ALERTA] Observer Ward disponível na loja!",
		})
	}

	return out
}

func bottleRune(items map[string]dota.Item) string {
	for _, item := range items {
		if item.ContainsRune != "" && item.ContainsRune != "empty" {
			return item.ContainsRune
		}
	}
	return ""
}

func (e *Engine) canFire(id string, clock int, cooldown int) bool {
	if last, ok := e.lastFired[id]; ok && (clock-last) < cooldown {
		return false
	}
	e.lastFired[id] = clock
	return true
}

func hasTP(items map[string]dota.Item) bool {
	for _, item := range items {
		if item.Name == "item_tpscroll" || item.Name == "item_travel_boots" || item.Name == "item_travel_boots_2" {
			return true
		}
	}
	return false
}

func hasStashItems(items map[string]dota.Item) bool {
	for slot, item := range items {
		if strings.HasPrefix(slot, "stash") && item.Name != "" && item.Name != "empty" {
			return true
		}
	}
	return false
}

func isSupport(gs dota.GameState) bool {
	if gs.Player.WardsPurchased > 0 || gs.Player.CampStacked > 0 {
		return true
	}
	for _, item := range gs.Items {
		switch item.Name {
		case "item_ward_observer", "item_ward_sentry", "item_ward_dispenser", "item_smoke_of_deceit", "item_blood_grenade":
			return true
		}
	}
	return false
}
