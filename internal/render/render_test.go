package render

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/pithos-day/apcheck/internal/config"
	"github.com/pithos-day/apcheck/internal/game"
	"github.com/pithos-day/apcheck/internal/tracker"
)

var now = time.Date(2026, 12, 13, 16, 14, 0, 0, time.Local)

func entry(key, icon string, current, max int, recover int64) tracker.Entry {
	s, _ := game.ByKey(key)
	return tracker.Entry{Spec: s, Icon: icon, HasData: true,
		Stamina: game.Stamina{Current: current, Max: max, Recover: recover, FetchedAt: now}}
}

func snapshot(entries ...tracker.Entry) tracker.Snapshot {
	return tracker.Snapshot{Entries: entries, FetchedAt: now, Now: now}
}

func defaultTemplates() WaybarTemplates {
	c := config.Default()
	return WaybarTemplates{Text: c.Waybar.Text, Tooltip: c.Waybar.Tooltip}
}

func TestFormatDuration(t *testing.T) {
	tests := map[int64]string{0: "00h00m", 59: "00h00m", 4680: "01h18m", 106068: "29h27m", -5: "00h00m"}
	for in, want := range tests {
		if got := FormatDuration(in); got != want {
			t.Errorf("FormatDuration(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestWaybar(t *testing.T) {
	s := snapshot(entry("hsr", "H", 287, 300, 4680), entry("zzz", "Z", 100, 240, 50400))
	out := Waybar(s, defaultTemplates(), 0.9)

	if out.Text != "H 287 Z 100" {
		t.Errorf("Text = %q", out.Text)
	}
	for _, want := range []string{"H 287/300\n完全回復まで: 01h18m", "Z 100/240", "最終取得: 16:14:00"} {
		if !strings.Contains(out.Tooltip, want) {
			t.Errorf("Tooltip does not contain %q:\n%s", want, out.Tooltip)
		}
	}
	if got := strings.Join(out.Class, ","); got != "near-full,hsr-near-full" {
		t.Errorf("Class = %q, want %q", got, "near-full,hsr-near-full")
	}
	if out.Percentage != 95 {
		t.Errorf("Percentage = %d, want 95", out.Percentage)
	}
	if out.Alt != "near-full" {
		t.Errorf("Alt = %q, want near-full", out.Alt)
	}
}

func TestWaybarAlt(t *testing.T) {
	tests := []struct {
		name string
		s    tracker.Snapshot
		want string
	}{
		{"normal", snapshot(entry("hsr", "H", 100, 300, 72000)), "normal"},
		{"near-full", snapshot(entry("hsr", "H", 100, 300, 72000), entry("zzz", "Z", 230, 240, 3600)), "near-full"},
		{"full wins", snapshot(entry("zzz", "Z", 230, 240, 3600), entry("hsr", "H", 300, 300, 0)), "full"},
		{"no data", tracker.Snapshot{Entries: []tracker.Entry{{Spec: game.All()[0]}}, Now: now}, "error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Waybar(tt.s, defaultTemplates(), 0.9).Alt; got != tt.want {
				t.Errorf("Alt = %q, want %q", got, tt.want)
			}
		})
	}
	if got := WaybarError("x", "y").Alt; got != "error" {
		t.Errorf("WaybarError Alt = %q, want error", got)
	}
}

func TestWaybarClasses(t *testing.T) {
	stale := snapshot(entry("hsr", "H", 300, 300, 0))
	stale.Stale, stale.Err = true, errors.New("HTTP 502 <Bad Gateway>")

	noData := tracker.Snapshot{Entries: []tracker.Entry{{Spec: stale.Entries[0].Spec}}, Now: now,
		Stale: true, AuthError: true, Err: errors.New("not logged in")}

	tests := []struct {
		name      string
		s         tracker.Snapshot
		wantClass string
		wantText  string
		inTooltip string
	}{
		{"full and stale", stale, "full,hsr-full,stale", "H 300", "HTTP 502 &lt;Bad Gateway&gt;"},
		{"no data", noData, "auth-error", "AP --", "not logged in"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := Waybar(tt.s, defaultTemplates(), 0.9)
			if got := strings.Join(out.Class, ","); got != tt.wantClass {
				t.Errorf("Class = %q, want %q", got, tt.wantClass)
			}
			if out.Text != tt.wantText {
				t.Errorf("Text = %q, want %q", out.Text, tt.wantText)
			}
			if !strings.Contains(out.Tooltip, tt.inTooltip) {
				t.Errorf("Tooltip = %q, want it to contain %q", out.Tooltip, tt.inTooltip)
			}
		})
	}
}

func TestWaybarPerGameClasses(t *testing.T) {
	s := snapshot(entry("gi", "G", 100, 200, 48000), entry("hsr", "H", 300, 300, 0), entry("zzz", "Z", 230, 240, 3600))
	if got := strings.Join(Waybar(s, defaultTemplates(), 0.9).Class, ","); got != "full,hsr-full,zzz-near-full" {
		t.Errorf("Class = %q", got)
	}
}

func TestWaybarBrokenTemplate(t *testing.T) {
	s := snapshot(entry("hsr", "H", 1, 300, 1))
	for _, tmpl := range []string{"{{.Nosuch}}", "{{range}}"} {
		out := Waybar(s, WaybarTemplates{Text: tmpl, Tooltip: ""}, 0.9)
		if len(out.Class) != 1 || out.Class[0] != "error" {
			t.Errorf("template %q: Class = %v, want [error]", tmpl, out.Class)
		}
	}
}

func TestWriteWaybarIsOneLine(t *testing.T) {
	var b bytes.Buffer
	if err := WriteWaybar(&b, Waybar(snapshot(entry("hsr", "H", 1, 300, 1)), defaultTemplates(), 0.9)); err != nil {
		t.Fatal(err)
	}
	if strings.Count(b.String(), "\n") != 1 {
		t.Errorf("output is not one line: %q", b.String())
	}
	var v map[string]any
	if err := json.Unmarshal(b.Bytes(), &v); err != nil {
		t.Errorf("invalid JSON: %v", err)
	}
}

func TestShortDuration(t *testing.T) {
	tests := map[time.Duration]string{0: "0m", 30 * time.Second: "0m", 4 * time.Minute: "4m", 64 * time.Minute: "1h4m", 2 * time.Hour: "2h0m"}
	for in, want := range tests {
		if got := shortDuration(in); got != want {
			t.Errorf("shortDuration(%s) = %q, want %q", in, got, want)
		}
	}
}

func TestTable(t *testing.T) {
	s := snapshot(entry("hsr", "H", 287, 300, 4680), entry("zzz", "Z", 240, 240, 0))
	s.Entries = append(s.Entries, tracker.Entry{Spec: game.All()[0]})
	s.Now = now.Add(4 * time.Minute)

	var b bytes.Buffer
	if err := Table(&b, s, 0.9); err != nil {
		t.Fatal(err)
	}
	want := `GAME  STAMINA  FULL IN  FULL AT
hsr   287/300  01h18m   17:32
zzz   240/240  -        full
gi    --       -        -

last fetch: 16:14:00 (4m ago)
`
	if b.String() != want {
		t.Errorf("got:\n%s\nwant:\n%s", b.String(), want)
	}
}

func TestJSON(t *testing.T) {
	var b bytes.Buffer
	if err := JSON(&b, snapshot(entry("hsr", "H", 287, 300, 4680))); err != nil {
		t.Fatal(err)
	}
	var got statusJSON
	if err := json.Unmarshal(b.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	g := got.Games[0]
	if g.Key != "hsr" || g.Current != 287 || g.Max != 300 || g.RecoverSeconds != 4680 || g.FullAt == nil {
		t.Errorf("games[0] = %+v", g)
	}
}
