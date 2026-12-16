package review

import (
	"strings"
	"testing"

	"github.com/BrightGir/game-ai-helper/internal/dota"
)

func TestTracker_PostGameSummary(t *testing.T) {
	tr := NewTracker()

	inProgress := dota.GameState{
		Map: dota.Map{
			MatchID:   "match_123",
			GameState: "DOTA_GAMERULES_STATE_GAME_IN_PROGRESS",
			ClockTime: 1845,
		},
		Hero: dota.Hero{Name: "npc_dota_hero_juggernaut"},
		Player: dota.Player{
			Kills:    10,
			Deaths:   2,
			Assists:  8,
			LastHits: 240,
			GPM:      620,
			XPM:      710,
		},
	}

	if _, ok := tr.Update(inProgress); ok {
		t.Fatal("expected no summary while game is in progress")
	}

	postGame := dota.GameState{
		Map: dota.Map{
			MatchID:   "match_123",
			GameState: "DOTA_GAMERULES_STATE_POST_GAME",
		},
	}

	summary, ok := tr.Update(postGame)
	if !ok {
		t.Fatal("expected post-game summary")
	}
	if !strings.Contains(summary, "10/2/8") || !strings.Contains(summary, "GPM: 620") {
		t.Fatalf("unexpected summary format: %s", summary)
	}

	// Second call for same match should not duplicate
	if _, ok := tr.Update(postGame); ok {
		t.Fatal("expected no duplicate summary for same match")
	}
}
