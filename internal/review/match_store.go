package review

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// MatchContext persists live visual summaries and post-game review data per match ID.
type MatchContext struct {
	MatchID           string    `json:"match_id"`
	Hero              string    `json:"hero"`
	UpdatedAt         time.Time `json:"updated_at"`
	LastVisualContext string    `json:"last_visual_context"`
	VisualHistory     []string  `json:"visual_history,omitempty"`
	PostGameSummary   string    `json:"post_game_summary,omitempty"`
}

// MatchStore manages reading and writing MatchContext JSON files under storage/matches/.
type MatchStore struct {
	dir string
	mu  sync.Mutex
}

// NewMatchStore creates a MatchStore rooted at dir (e.g. "storage/matches").
func NewMatchStore(dir string) *MatchStore {
	return &MatchStore{dir: dir}
}

// AppendVisualContext records a new visual summary for matchID and persists it to disk.
func (s *MatchStore) AppendVisualContext(matchID, hero, summary string) error {
	if matchID == "" || summary == "" {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	mc := s.loadLocked(matchID)
	mc.MatchID = matchID
	if hero != "" {
		mc.Hero = hero
	}
	mc.UpdatedAt = time.Now()
	mc.LastVisualContext = summary
	mc.VisualHistory = append(mc.VisualHistory, summary)
	return s.saveLocked(mc)
}

// SaveSummary records the post-game summary for matchID.
func (s *MatchStore) SaveSummary(matchID, hero, summary string) error {
	if matchID == "" || summary == "" {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	mc := s.loadLocked(matchID)
	mc.MatchID = matchID
	if hero != "" {
		mc.Hero = hero
	}
	mc.UpdatedAt = time.Now()
	mc.PostGameSummary = summary
	return s.saveLocked(mc)
}

func (s *MatchStore) loadLocked(matchID string) MatchContext {
	path := filepath.Join(s.dir, matchID+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		return MatchContext{MatchID: matchID}
	}
	var mc MatchContext
	if err := json.Unmarshal(data, &mc); err != nil {
		return MatchContext{MatchID: matchID}
	}
	return mc
}

func (s *MatchStore) saveLocked(mc MatchContext) error {
	if err := os.MkdirAll(s.dir, 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(mc, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(s.dir, mc.MatchID+".json"), data, 0644)
}
