package geminilive

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestClient_SetupSendAndListen(t *testing.T) {
	upgrader := websocket.Upgrader{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()

		// 1. Expect setup message and reply with setupComplete
		_, setupRaw, err := conn.ReadMessage()
		if err != nil {
			return
		}
		if !strings.Contains(string(setupRaw), "models/gemini-3-flash-live") {
			t.Errorf("unexpected setup message: %s", setupRaw)
		}
		_ = conn.WriteMessage(websocket.TextMessage, []byte(`{"setupComplete":{}}`))

		// 2. Expect realtimeInput text message
		_, msgRaw, err := conn.ReadMessage()
		if err != nil {
			return
		}
		if !strings.Contains(string(msgRaw), "qual item fazer?") {
			t.Errorf("unexpected client message: %s", msgRaw)
		}

		// 3. Send serverContent response
		resp := map[string]any{
			"serverContent": map[string]any{
				"modelTurn": map[string]any{
					"parts": []map[string]any{
						{"text": "Faça BKB agora!"},
					},
				},
			},
		}
		b, _ := json.Marshal(resp)
		_ = conn.WriteMessage(websocket.TextMessage, b)
	}))
	defer srv.Close()

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	client, err := ConnectURL(ctx, wsURL, "gemini-3-flash-live", "Você é um coach de Dota 2.")
	if err != nil {
		t.Fatalf("ConnectURL failed: %v", err)
	}
	defer client.Close()

	if err := client.SendText("qual item fazer?"); err != nil {
		t.Fatalf("SendText failed: %v", err)
	}

	gotCh := make(chan string, 1)
	go func() {
		_ = client.Listen(ctx, func(txt string) {
			gotCh <- txt
		})
	}()

	select {
	case got := <-gotCh:
		if got != "Faça BKB agora!" {
			t.Fatalf("expected 'Faça BKB agora!', got %q", got)
		}
	case <-ctx.Done():
		t.Fatal("timed out waiting for live response")
	}
}
