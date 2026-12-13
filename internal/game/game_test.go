package game

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/pithos-day/apcheck/internal/hoyolab"
)

// 実際の API のレスポンスから、必要なフィールドの形だけを残したもの。
// 原神の resin_recovery_time は文字列、スターレイルは数値で返る。
var noteResponses = map[string]string{
	"/game_record/genshin/api/dailyNote": `{"current_resin":152,"max_resin":200,"resin_recovery_time":"18624"}`,
	"/game_record/hkrpg/api/note":        `{"current_stamina":5,"max_stamina":300,"stamina_recover_time":106068}`,
	"/event/game_record_zzz/api/zzz/note": `{"energy":{"progress":{"current":240,"max":240},"restore":0,
		"stamina_full_ts":"1797147174"}}`,
}

func TestFetch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("role_id") != "100" || r.URL.Query().Get("server") != "srv" {
			t.Errorf("query = %q", r.URL.RawQuery)
		}
		body, ok := noteResponses[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		fmt.Fprintf(w, `{"retcode":0,"message":"OK","data":%s}`, body)
	}))
	defer srv.Close()

	c := hoyolab.NewClient("")
	c.BBSBase, c.ZZZBase = srv.URL, srv.URL
	now := time.Unix(1700000000, 0)
	role := hoyolab.Role{RoleID: "100", Region: "srv"}

	want := map[string]Stamina{
		"gi":  {Current: 152, Max: 200, Recover: 18624},
		"hsr": {Current: 5, Max: 300, Recover: 106068},
		"zzz": {Current: 240, Max: 240, Recover: 0},
	}
	for _, spec := range All() {
		t.Run(spec.Key, func(t *testing.T) {
			got, err := spec.Fetch(context.Background(), c, role, now)
			if err != nil {
				t.Fatal(err)
			}
			w := want[spec.Key]
			w.FetchedAt = now
			if got != w {
				t.Errorf("got %+v, want %+v", got, w)
			}
		})
	}
}

func TestByKeyIgnoresCase(t *testing.T) {
	if s, ok := ByKey("HSR"); !ok || s.GameID != 6 {
		t.Errorf("ByKey(HSR) = %+v, %v", s, ok)
	}
}

func TestByGameID(t *testing.T) {
	if s, ok := ByGameID(8); !ok || s.Key != "zzz" {
		t.Errorf("ByGameID(8) = %+v, %v", s, ok)
	}
	if _, ok := ByGameID(1); ok {
		t.Errorf("ByGameID(1) found, want not found (Honkai Impact 3rd is unsupported)")
	}
}

func TestFetchRejectsEmptyData(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"retcode":0,"message":"OK","data":null}`)
	}))
	defer srv.Close()
	c := hoyolab.NewClient("")
	c.BBSBase, c.ZZZBase = srv.URL, srv.URL
	for _, spec := range All() {
		if _, err := spec.Fetch(context.Background(), c, hoyolab.Role{}, time.Now()); err == nil {
			t.Errorf("%s: err = nil for empty data", spec.Key)
		}
	}
}
