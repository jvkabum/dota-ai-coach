package geminilive

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/gorilla/websocket"
)

const defaultEndpoint = "wss://generativelanguage.googleapis.com/ws/google.ai.generativelanguage.v1beta.GenerativeService.BidiGenerateContent"

// Client manages a bidirectional WebSocket session with the Gemini Live API.
type Client struct {
	conn *websocket.Conn
	mu   sync.Mutex
}

// Connect opens a WebSocket connection to Gemini Live API and sends the initial setup message.
func Connect(ctx context.Context, apiKey, model, systemInstruction string) (*Client, error) {
	return ConnectURL(ctx, fmt.Sprintf("%s?key=%s", defaultEndpoint, apiKey), model, systemInstruction)
}

// ConnectURL opens a WebSocket connection to a custom URL (useful for testing) and sends setup.
func ConnectURL(ctx context.Context, wsURL, model, systemInstruction string) (*Client, error) {
	conn, _, err := websocket.DefaultDialer.DialContext(ctx, wsURL, nil)
	if err != nil {
		return nil, fmt.Errorf("geminilive dial: %w", err)
	}

	c := &Client{conn: conn}
	setupMsg := map[string]any{
		"setup": map[string]any{
			"model": fmt.Sprintf("models/%s", model),
			"generationConfig": map[string]any{
				"responseModalities": []string{"AUDIO"},
			},
			"outputAudioTranscription": map[string]any{},
			"systemInstruction": map[string]any{
				"parts": []map[string]any{
					{"text": systemInstruction},
				},
			},
		},
	}

	if err := c.writeJSON(setupMsg); err != nil {
		conn.Close()
		return nil, fmt.Errorf("geminilive setup: %w", err)
	}

	// Wait for setupComplete before sending any input
	if _, _, err := conn.ReadMessage(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("geminilive setupComplete: %w", err)
	}

	return c, nil
}

// SendText sends a user text turn to the live session.
func (c *Client) SendText(text string) error {
	msg := map[string]any{
		"realtimeInput": map[string]any{
			"text": text,
		},
	}
	return c.writeJSON(msg)
}

// SendImageFrame streams a JPEG video/screen frame to the live session.
func (c *Client) SendImageFrame(jpegBytes []byte) error {
	msg := map[string]any{
		"realtimeInput": map[string]any{
			"video": map[string]any{
				"mimeType": "image/jpeg",
				"data":     base64.StdEncoding.EncodeToString(jpegBytes),
			},
		},
	}
	return c.writeJSON(msg)
}

// Listen reads server responses and forwards text parts to onText until the connection closes.
func (c *Client) Listen(ctx context.Context, onText func(string)) error {
	return c.ListenWithAudio(ctx, onText, nil)
}

// ListenWithAudio reads server responses and forwards text and raw PCM audio chunks.
func (c *Client) ListenWithAudio(ctx context.Context, onText func(string), onAudio func([]byte)) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		_, data, err := c.conn.ReadMessage()
		if err != nil {
			return err
		}

		var resp struct {
			ServerContent *struct {
				ModelTurn *struct {
					Parts []struct {
						Text       string `json:"text"`
						InlineData *struct {
							Data string `json:"data"`
						} `json:"inlineData"`
					} `json:"parts"`
				} `json:"modelTurn"`
				OutputTranscription *struct {
					Text string `json:"text"`
				} `json:"outputTranscription"`
			} `json:"serverContent"`
		}

		if err := json.Unmarshal(data, &resp); err != nil {
			continue
		}
		if resp.ServerContent != nil {
			if resp.ServerContent.OutputTranscription != nil && resp.ServerContent.OutputTranscription.Text != "" && onText != nil {
				onText(resp.ServerContent.OutputTranscription.Text)
			}
			if resp.ServerContent.ModelTurn != nil {
				for _, p := range resp.ServerContent.ModelTurn.Parts {
					if p.Text != "" && onText != nil {
						onText(p.Text)
					}
					if p.InlineData != nil && p.InlineData.Data != "" && onAudio != nil {
						if pcm, err := base64.StdEncoding.DecodeString(p.InlineData.Data); err == nil {
							onAudio(pcm)
						}
					}
				}
			}
		}
	}
}

// Close closes the underlying WebSocket connection.
func (c *Client) Close() error {
	return c.conn.Close()
}

func (c *Client) writeJSON(v any) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.conn.WriteJSON(v)
}
