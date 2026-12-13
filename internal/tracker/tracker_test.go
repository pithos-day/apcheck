package tracker

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/pithos-day/apcheck/internal/cache"
	"github.com/pithos-day/apcheck/internal/config"
	"github.com/pithos-day/apcheck/internal/game"
	"github.com/pithos-day/apcheck/internal/hoyolab"
)

type fakeAPI struct {
	notes   atomic.Int32 // ノートの取得回数
	retcode atomic.Int32
	down    atomic.Bool
}

func (f *fakeAPI) serve(w http.ResponseWriter, r *http.Request) {
	if f.down.Load() {
		http.Error(w, "down", http.StatusBadGateway)
		return
	}
	if rc := f.retcode.Load(); rc != 0 {
		fmt.Fprintf(w, `{"retcode":%d,"message":"error","data":null}`, rc)
		return
	}
	var data string
	switch r.URL.Path {
	case "/community/user/wapi/getUserFullInfo":
		data = `{"user_info":{"uid":"42"}}`
	case "/game_record/card/wapi/getGameRecordCard":
		data = `{"list":[{"game_id":6,"game_role_id":"800000001","region":"prod_official_asia"}]}`
	case "/game_record/hkrpg/api/note":
		f.notes.Add(1)
		data = `{"current_stamina":290,"max_stamina":300,"stamina_recover_time":3600}`
	default:
		http.NotFound(w, r)
		return
	}
	fmt.Fprintf(w, `{"retcode":0,"message":"OK","data":%s}`, data)
}

type harness struct {
	t    *testing.T
	api  *fakeAPI
	opts Options
}

func newHarness(t *testing.T, keys ...string) *harness {
	t.Helper()
	api := &fakeAPI{}
	srv := httptest.NewServer(http.HandlerFunc(api.serve))
	t.Cleanup(srv.Close)

	dir := t.TempDir()
	var specs []game.Spec
	for _, k := range keys {
		s, _ := game.ByKey(k)
		specs = append(specs, s)
	}
	return &harness{t: t, api: api, opts: Options{
		Paths:  config.Paths{Cache: filepath.Join(dir, "cache.json"), Lock: filepath.Join(dir, "cache.lock")},
		Config: config.Default(),
		Games:  specs,
		Now:    time.Unix(1700000000, 0),
		NewClient: func(context.Context) (*hoyolab.Client, error) {
			c := hoyolab.NewClient("ltoken=x; ltuid=1")
			c.BBSBase, c.ZZZBase = srv.URL, srv.URL
			return c, nil
		},
	}}
}

func (h *harness) update(after time.Duration) Snapshot {
	h.t.Helper()
	o := h.opts
	o.Now = o.Now.Add(after)
	return Update(context.Background(), o)
}

func TestUpdateUsesCacheUntilRefreshInterval(t *testing.T) {
	h := newHarness(t, "hsr")

	s := h.update(0)
	if !s.Fetched || s.Stale || !s.Usable() {
		t.Fatalf("first update: %+v", s)
	}
	s = h.update(10 * time.Minute)
	if s.Fetched {
		t.Error("fetched again within refresh_interval")
	}
	// 10 分で 1 回分（6 分）だけ回復している。
	if got := s.Entries[0].Stamina.Current; got != 291 {
		t.Errorf("Current = %d, want 291", got)
	}
	if s = h.update(30 * time.Minute); !s.Fetched {
		t.Error("did not fetch after refresh_interval")
	}
	if got := h.api.notes.Load(); got != 2 {
		t.Errorf("note requests = %d, want 2", got)
	}
}

func TestUpdateKeepsCacheOnFailureAndBacksOff(t *testing.T) {
	h := newHarness(t, "hsr")
	h.update(0)
	h.api.down.Store(true)

	s := h.update(31 * time.Minute)
	if !s.Fetched || !s.Stale || s.AuthError {
		t.Fatalf("failed update: %+v", s)
	}
	// 31 分で 5 回分回復している。
	if !s.Usable() || s.Entries[0].Stamina.Current != 295 {
		t.Errorf("cached data not used: %+v", s.Entries[0])
	}
	if s = h.update(32 * time.Minute); s.Fetched {
		t.Error("retried within retryAfterError")
	}
	h.api.down.Store(false)
	if s = h.update(37 * time.Minute); !s.Fetched || s.Stale {
		t.Errorf("did not recover after retryAfterError: %+v", s)
	}
}

func TestUpdateAuthError(t *testing.T) {
	h := newHarness(t, "hsr")
	h.api.retcode.Store(-100)

	s := h.update(0)
	if !s.AuthError || s.Usable() {
		t.Fatalf("auth error update: %+v", s)
	}
	// 認証エラーのあとは refresh_interval まで待つ。
	if s = h.update(10 * time.Minute); s.Fetched {
		t.Error("retried within refresh_interval after an auth error")
	}
}

func TestUpdateNotLoggedIn(t *testing.T) {
	h := newHarness(t, "hsr")
	h.opts.NewClient = func(context.Context) (*hoyolab.Client, error) { return nil, ErrNotLoggedIn }
	if s := h.update(0); !s.AuthError || s.Err == nil {
		t.Errorf("not logged in: %+v", s)
	}
}

func TestUpdateMissingRoleDoesNotBlockOthers(t *testing.T) {
	h := newHarness(t, "gi", "hsr") // fake のアカウントには HSR のロールしかない
	s := h.update(0)
	if !s.Stale || s.Err == nil {
		t.Errorf("missing role was not reported: %+v", s)
	}
	if s.Entries[0].HasData || !s.Entries[1].HasData {
		t.Errorf("entries = %+v", s.Entries)
	}
}

func TestUpdateWithoutLockReadsCache(t *testing.T) {
	h := newHarness(t, "hsr")
	h.update(0)
	unlock, err := cache.Lock(context.Background(), h.opts.Paths.Lock)
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	o := h.opts
	o.Force = true
	s := Update(ctx, o)
	if s.Fetched || !s.Usable() {
		t.Errorf("update while locked: %+v", s)
	}
}

func TestUpdateConfirmsBeforeNotification(t *testing.T) {
	h := newHarness(t, "hsr")
	h.update(0)
	asked := 0
	h.opts.NeedsFresh = func(*cache.Cache, Snapshot) bool { asked++; return true }

	// confirmAge より新しいデータなら取り直さない。
	if s := h.update(time.Minute); s.Fetched {
		t.Error("confirmed with fresh data")
	}
	if s := h.update(10 * time.Minute); !s.Fetched {
		t.Error("did not confirm before notification")
	}
	if asked != 1 {
		t.Errorf("NeedsFresh was called %d times, want 1", asked)
	}
}
