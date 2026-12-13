package cache

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/pithos-day/apcheck/internal/game"
)

func TestSaveLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "apcheck", "cache.json")
	now := time.Unix(1700000000, 0).UTC()
	want := Cache{
		AccountUID: "42",
		Games:      map[string]game.Stamina{"hsr": {Current: 250, Max: 300, Recover: 18000, FetchedAt: now}},
	}
	if err := Save(path, want); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("perm = %o, want 600", perm)
	}
	got := Load(path)
	if got.AccountUID != "42" || got.Games["hsr"] != want.Games["hsr"] {
		t.Errorf("got %+v", got)
	}
}

func TestLoadBroken(t *testing.T) {
	dir := t.TempDir()
	tests := map[string]string{
		"missing":     "",
		"invalid":     "{",
		"old version": `{"version":0,"account_uid":"42"}`,
	}
	for name, body := range tests {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(dir, name+".json")
			if body != "" {
				if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if got := Load(path); got.AccountUID != "" || got.Version != version {
				t.Errorf("got %+v, want empty cache", got)
			}
		})
	}
}

func TestLockExclusive(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cache.lock")
	unlock, err := Lock(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	if _, err := Lock(ctx, path); err == nil {
		t.Error("second Lock succeeded while the first is held")
	}

	unlock()
	unlock2, err := Lock(context.Background(), path)
	if err != nil {
		t.Fatalf("Lock after unlock: %v", err)
	}
	unlock2()
}
