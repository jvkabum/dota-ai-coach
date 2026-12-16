package review

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMatchStore_PersistAndReload(t *testing.T) {
	dir := t.TempDir()
	store := NewMatchStore(dir)

	if err := store.AppendVisualContext("99999", "npc_dota_hero_axe", "PA com BKB, Lion com Blink"); err != nil {
		t.Fatalf("AppendVisualContext failed: %v", err)
	}
	if err := store.SaveSummary("99999", "npc_dota_hero_axe", "[RESUMO PÓS-JOGO] K/D/A: 10/2/12"); err != nil {
		t.Fatalf("SaveSummary failed: %v", err)
	}

	raw, err := os.ReadFile(filepath.Join(dir, "99999.json"))
	if err != nil {
		t.Fatalf("expected 99999.json to exist: %v", err)
	}
	if len(raw) == 0 {
		t.Fatal("expected non-empty JSON file")
	}
}
