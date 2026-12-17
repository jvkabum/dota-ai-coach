package geminilive

import (
	"context"
	"strings"
	"sync"
	"time"
)

// Adapter wraps a Gemini Live WebSocket session to implement the ai.Client interface.
type Adapter struct {
	apiKey  string
	model   string
	mu      sync.Mutex
	client  *Client
	respCh  chan string
	audioCh chan []byte
	onAudio func([]byte)
}

// SetAudioHandler registers a callback for native PCM 24kHz audio chunks from Gemini Live.
func (a *Adapter) SetAudioHandler(fn func([]byte)) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.onAudio = fn
}

// NewAdapter creates a new Gemini Live ai.Client adapter.
func NewAdapter(apiKey, model string) *Adapter {
	return &Adapter{
		apiKey:  apiKey,
		model:   model,
		respCh:  make(chan string, 16),
		audioCh: make(chan []byte, 64),
	}
}

// SendScreenFrame streams a JPEG screenshot to the active Gemini Live session, if connected.
func (a *Adapter) SendScreenFrame(jpegBytes []byte) error {
	a.mu.Lock()
	c := a.client
	a.mu.Unlock()
	if c == nil {
		return nil
	}
	return c.SendImageFrame(jpegBytes)
}

// Ask sends the prompt over the persistent WebSocket and collects the response.
func (a *Adapter) Ask(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	prompt := userPrompt
	if systemPrompt != "" {
		prompt = systemPrompt + "\n\n" + userPrompt
	}
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.client == nil {
		dialCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		c, err := Connect(dialCtx, a.apiKey, a.model, "Você é um coach especialista em Dota 2. REGRA ABSOLUTA: Responda e fale APENAS em Português do Brasil (pt-BR). Nunca fale em inglês.")
		cancel()
		if err != nil {
			return "", err
		}
		a.client = c
		go func() {
			_ = c.ListenWithAudio(context.Background(), func(txt string) {
				select {
				case a.respCh <- txt:
				default:
				}
			}, func(pcm []byte) {
				select {
				case a.audioCh <- pcm:
				default:
				}
			})
			a.mu.Lock()
			if a.client == c {
				a.client = nil
			}
			a.mu.Unlock()
		}()
	}

	// Drain any stale chunks
	for len(a.respCh) > 0 {
		<-a.respCh
	}
	for len(a.audioCh) > 0 {
		<-a.audioCh
	}

	if err := a.client.SendText(prompt); err != nil {
		_ = a.client.Close()
		a.client = nil
		return "", err
	}

	var sb strings.Builder
	var audioBuf []byte
	idle := time.NewTimer(1500 * time.Millisecond)
	defer idle.Stop()

	flushAudio := func() {
		if len(audioBuf) > 0 && a.onAudio != nil {
			go a.onAudio(audioBuf)
		}
	}

	for {
		select {
		case <-ctx.Done():
			flushAudio()
			return sb.String(), ctx.Err()
		case chunk := <-a.respCh:
			sb.WriteString(chunk)
			if !idle.Stop() {
				select {
				case <-idle.C:
				default:
				}
			}
			idle.Reset(600 * time.Millisecond)
		case pcm := <-a.audioCh:
			audioBuf = append(audioBuf, pcm...)
			if !idle.Stop() {
				select {
				case <-idle.C:
				default:
				}
			}
			idle.Reset(600 * time.Millisecond)
		case <-idle.C:
			flushAudio()
			if sb.Len() > 0 {
				return strings.TrimSpace(sb.String()), nil
			}
			return "", nil
		}
	}
}
