package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func keys(t *testing.T, c Config, only ...string) string {
	t.Helper()
	specs, err := c.Enabled(only)
	if err != nil {
		t.Fatal(err)
	}
	var ks []string
	for _, s := range specs {
		ks = append(ks, s.Key)
	}
	return strings.Join(ks, ",")
}

func TestLoadMissingFileUsesDefaults(t *testing.T) {
	c, err := Load(filepath.Join(t.TempDir(), "nosuch.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if c.RefreshInterval.Std() != 30*time.Minute {
		t.Errorf("RefreshInterval = %s, want 30m", c.RefreshInterval.Std())
	}
	if got := keys(t, c); got != "gi,hsr,zzz" {
		t.Errorf("enabled = %q, want %q", got, "gi,hsr,zzz")
	}
	if c.Waybar.Text == "" || c.Waybar.Tooltip == "" {
		t.Error("waybar templates are empty")
	}
	// アイコンは Nerd Font の私用領域の文字なので、エディタで消えないようエスケープで書いている。
	for key, want := range map[string]string{"gi": "\uF186", "hsr": "\U000F051B", "zzz": "\U000F0084"} {
		if got := c.Games[key].Icon; got != want {
			t.Errorf("games.%s.icon = %q, want %q", key, got, want)
		}
	}
}

func TestLoadMergesGames(t *testing.T) {
	c, err := Load(writeConfig(t, `
refresh_interval = "10m"
[games.gi]
enabled = false
[games.zzz]
uid = "1300000001"
`))
	if err != nil {
		t.Fatal(err)
	}
	if c.RefreshInterval.Std() != 10*time.Minute {
		t.Errorf("RefreshInterval = %s, want 10m", c.RefreshInterval.Std())
	}
	if got := keys(t, c); got != "hsr,zzz" {
		t.Errorf("enabled = %q, want %q", got, "hsr,zzz")
	}
	zzz := c.Games["zzz"]
	if zzz.Icon == "" {
		t.Error("games.zzz.icon was not filled from defaults")
	}
	if zzz.UID != "1300000001" {
		t.Errorf("games.zzz.uid = %q", zzz.UID)
	}
	// テンプレートなど、書かなかった項目は既定値のまま。
	if c.Waybar.Text != Default().Waybar.Text {
		t.Error("waybar.text was not kept as default")
	}
}

func TestLoadErrors(t *testing.T) {
	tests := map[string]string{
		"unknown game":    "[games.hi3]\nenabled = true\n",
		"unknown field":   "refresh = \"10m\"\n",
		"too short":       "refresh_interval = \"10s\"\n",
		"bad ratio":       "near_full_ratio = 1.5\n",
		"bad duration":    "refresh_interval = \"soon\"\n",
		"negative before": "[notify]\nbefore = [\"-5m\"]\n",
		"invalid toml":    "refresh_interval = \n",
	}
	for name, body := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := Load(writeConfig(t, body)); err == nil {
				t.Error("err = nil, want an error")
			}
		})
	}
}

func TestEnabledOverride(t *testing.T) {
	c := Default()
	if got := keys(t, c, "zzz", "HSR"); got != "zzz,hsr" {
		t.Errorf("enabled = %q, want %q", got, "zzz,hsr")
	}
	if _, err := c.Enabled([]string{"hi3"}); err == nil {
		t.Error("err = nil for unknown game")
	}
}

func TestLoadReplacesNotifyBefore(t *testing.T) {
	c, err := Load(writeConfig(t, "[notify]\nbefore = [\"10m\"]\n"))
	if err != nil {
		t.Fatal(err)
	}
	got := c.Notify.BeforeDurations()
	if len(got) != 1 || got[0] != 10*time.Minute {
		t.Errorf("before = %v, want [10m] (not merged with defaults)", got)
	}
}

func TestKnownGames(t *testing.T) {
	if got, want := knownGames(), "gi, hsr or zzz"; got != want {
		t.Errorf("knownGames() = %q, want %q", got, want)
	}
}
