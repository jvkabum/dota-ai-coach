package review

import (
	"fmt"

	"github.com/BrightGir/game-ai-helper/internal/dota"
)

// Tracker captures the latest in-progress match snapshot and emits a summary when the game ends.
type Tracker struct {
	lastInProgress *dota.GameState
	reportedMatch  string
}

// NewTracker creates a new post-match review tracker.
func NewTracker() *Tracker {
	return &Tracker{}
}

// Update records in-progress state and returns a formatted post-match summary once when POST_GAME is reached.
func (t *Tracker) Update(gs dota.GameState) (string, bool) {
	if gs.Map.GameState == "DOTA_GAMERULES_STATE_GAME_IN_PROGRESS" {
		cp := gs
		t.lastInProgress = &cp
		return "", false
	}

	if gs.Map.GameState == "DOTA_GAMERULES_STATE_POST_GAME" && t.lastInProgress != nil {
		matchID := gs.Map.MatchID
		if matchID != "" && matchID == t.reportedMatch {
			return "", false
		}
		t.reportedMatch = matchID
		snap := t.lastInProgress
		t.lastInProgress = nil

		mins := snap.Map.ClockTime / 60
		secs := snap.Map.ClockTime % 60
		summary := fmt.Sprintf(
			"[RESUMO PÓS-JOGO] %s | %02d:%02d | K/D/A: %d/%d/%d | LH: %d | GPM: %d | XPM: %d",
			snap.Hero.Name, mins, secs,
			snap.Player.Kills, snap.Player.Deaths, snap.Player.Assists,
			snap.Player.LastHits, snap.Player.GPM, snap.Player.XPM,
		)
		return summary, true
	}

	return "", false
}
