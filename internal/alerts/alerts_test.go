package alerts

import (
	"testing"

	"github.com/BrightGir/game-ai-helper/internal/dota"
)

func TestEngine_MapTimers(t *testing.T) {
	engine := NewEngine()

	gs := dota.GameState{
		Map: dota.Map{
			MatchID:   "m1",
			GameState: "DOTA_GAMERULES_STATE_GAME_IN_PROGRESS",
			ClockTime: 45,
		},
		Hero: dota.Hero{Alive: true, Name: "npc_dota_hero_axe"},
		Items: map[string]dota.Item{
			"teleport0": {Name: "item_tpscroll"},
		},
	}

	got := engine.Evaluate(gs)
	if len(got) != 1 || got[0].ID != "stack" {
		t.Fatalf("expected stack alert at 45s, got %+v", got)
	}

	// Same second should be deduplicated
	if again := engine.Evaluate(gs); len(again) != 0 {
		t.Fatalf("expected deduplicated empty slice, got %+v", again)
	}

	// Power rune at 105s (15s before 2:00, also coincides with :45 stack window)
	gs.Map.ClockTime = 105
	got = engine.Evaluate(gs)
	if len(got) != 2 || got[0].ID != "stack" || got[1].ID != "power_rune" {
		t.Fatalf("expected stack and power_rune alerts at 105s, got %+v", got)
	}
}

func TestEngine_HeroAlerts(t *testing.T) {
	engine := NewEngine()

	gs := dota.GameState{
		Map: dota.Map{
			MatchID:   "m2",
			GameState: "DOTA_GAMERULES_STATE_GAME_IN_PROGRESS",
			ClockTime: 90,
		},
		Hero: dota.Hero{Alive: true, Name: "npc_dota_hero_juggernaut"},
		Items: map[string]dota.Item{
			"stash0": {Name: "item_broadsword"},
		},
	}

	got := engine.Evaluate(gs)
	if len(got) != 2 {
		t.Fatalf("expected 2 alerts (no_tp + stash_items), got %+v", got)
	}
}

func TestEngine_GSIExtendedAlerts(t *testing.T) {
	engine := NewEngine()

	gs := dota.GameState{
		Map: dota.Map{
			MatchID:              "m3",
			GameState:            "DOTA_GAMERULES_STATE_GAME_IN_PROGRESS",
			ClockTime:            1300,
			WardPurchaseCooldown: 0,
		},
		Player: dota.Player{
			Gold: 1000,
		},
		Hero: dota.Hero{
			Alive:       true,
			Name:        "npc_dota_hero_storm_spirit",
			BuybackCost: 1500,
		},
		Items: map[string]dota.Item{
			"teleport0": {Name: "item_tpscroll"},
			"slot0":     {Name: "item_bottle", ContainsRune: "haste"},
		},
	}

	got := engine.Evaluate(gs)
	if len(got) != 3 {
		t.Fatalf("expected 3 alerts (bottle_rune, no_buyback_gold, ward_stock), got %+v", got)
	}
}
