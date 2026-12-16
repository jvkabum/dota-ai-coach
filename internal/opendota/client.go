package opendota

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// HeroStat represents public hero metadata and win/pick stats from OpenDota.
type HeroStat struct {
	ID            int      `json:"id"`
	Name          string   `json:"name"`
	LocalizedName string   `json:"localized_name"`
	Roles         []string `json:"roles"`
	ProPick       int      `json:"pro_pick"`
	ProWin        int      `json:"pro_win"`
}

// FetchHeroStats retrieves public hero statistics from OpenDota API.
func FetchHeroStats(ctx context.Context) ([]HeroStat, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.opendota.com/api/heroStats", nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("opendota request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("opendota status: %d", resp.StatusCode)
	}

	var stats []HeroStat
	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		return nil, fmt.Errorf("opendota decode: %w", err)
	}
	return stats, nil
}
