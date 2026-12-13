// Package tracker はキャッシュを見て必要なときだけ HoYoLAB から取得し、現在のスタミナを計算する。
package tracker

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/pithos-day/apcheck/internal/cache"
	"github.com/pithos-day/apcheck/internal/config"
	"github.com/pithos-day/apcheck/internal/game"
	"github.com/pithos-day/apcheck/internal/hoyolab"
)

const (
	// rolesTTL はロールの一覧を取り直す間隔。ロールはほとんど変わらない。
	rolesTTL = 24 * time.Hour
	// retryAfterError は取得に失敗したあと、次に試すまでの間隔。認証エラーなら refresh_interval まで待つ。
	retryAfterError = 5 * time.Minute
	// confirmAge より古いデータで通知しそうなときは、通知の前に取り直して確かめる。
	// ゲームでスタミナを使った分はキャッシュに反映されていないため。
	confirmAge = 5 * time.Minute
	// lockTimeout を過ぎてもロックが取れなければ、取得せずにキャッシュを読むだけにする。
	lockTimeout = 15 * time.Second
)

// ErrNotLoggedIn は NewClient が Cookie を見つけられなかったときに返す。
var ErrNotLoggedIn = errors.New("not logged in (run `apcheck login`)")

// ExpiredCookieHint は HoYoLAB の認証エラーのメッセージに付け足す、再ログインの案内。
const ExpiredCookieHint = "cookie may have expired; run `apcheck login`"

// Options は Update の入力。
type Options struct {
	Paths  config.Paths
	Config config.Config
	Games  []game.Spec
	Force  bool // キャッシュの新しさや直前の失敗に関係なく取得する
	Now    time.Time

	// NewClient は HoYoLAB のクライアントを作る。取得が必要になったときだけ呼ぶ。
	NewClient func(ctx context.Context) (*hoyolab.Client, error)
	// NeedsFresh は取得しなかったときに呼び、true なら（confirmAge より古いデータに限り）取り直す。
	// 通知の前に最新の値で確かめるために使う。
	NeedsFresh func(c *cache.Cache, s Snapshot) bool
	// AfterUpdate はロックを持ったまま、保存前のキャッシュと計算結果を渡して呼ぶ（通知の重複を防ぐため）。
	AfterUpdate func(ctx context.Context, c *cache.Cache, s Snapshot)
	// Logf は判定の経過を出す。nil なら出さない。
	Logf func(format string, args ...any)
}

// Entry は 1 つのゲームの、現在時刻でのスタミナ。
type Entry struct {
	Spec    game.Spec
	Icon    string
	Stamina game.Stamina // Now 時点に補間したもの
	HasData bool         // 一度も取得できていなければ false
}

// Snapshot は Update の結果。
type Snapshot struct {
	Entries   []Entry
	FetchedAt time.Time // 表示しているデータのうち最も古い取得時刻
	Fetched   bool      // 今回 API から取得したか
	Stale     bool      // 直近の取得が失敗している
	AuthError bool      // 直近の失敗が Cookie の不備による
	Err       error     // 直近の取得の失敗の内容
	Now       time.Time
}

// Usable は表示できるデータが 1 つでもあるかを返す。
func (s Snapshot) Usable() bool {
	for _, e := range s.Entries {
		if e.HasData {
			return true
		}
	}
	return false
}

// Update はロックを取ってキャッシュを読み、必要なら取得して保存し、現在のスタミナを返す。
// 取得に失敗してもキャッシュにあるデータで Snapshot を返し、失敗は Snapshot.Err に入れる。
func Update(ctx context.Context, o Options) Snapshot {
	logf := o.Logf
	if logf == nil {
		logf = func(string, ...any) {}
	}

	lockCtx, cancel := context.WithTimeout(ctx, lockTimeout)
	unlock, err := cache.Lock(lockCtx, o.Paths.Lock)
	cancel()
	if err != nil {
		// ロックが取れないなら、他のプロセスが更新中。保存はせず、今あるキャッシュで表示する。
		logf("lock: %v; reading cache without fetching", err)
		c := cache.Load(o.Paths.Cache)
		return snapshot(o, &c, false)
	}
	defer unlock()

	c := cache.Load(o.Paths.Cache)
	fetched := false
	if reason, ok := shouldFetch(o, &c); ok {
		logf("fetch: %s", reason)
		fetchAndRecord(ctx, o, &c, logf)
		fetched = true
	} else {
		logf("fetch: skipped (%s)", reason)
	}

	s := snapshot(o, &c, fetched)
	if !fetched && shouldConfirm(o, &c, s) {
		logf("fetch: confirming before notification")
		fetchAndRecord(ctx, o, &c, logf)
		s = snapshot(o, &c, true)
	}
	if o.AfterUpdate != nil {
		o.AfterUpdate(ctx, &c, s)
	}
	if err := cache.Save(o.Paths.Cache, c); err != nil {
		logf("save cache: %v", err)
	}
	return s
}

// shouldFetch は取得するかどうかと、その理由を返す。
func shouldFetch(o Options, c *cache.Cache) (string, bool) {
	if o.Force {
		return "forced", true
	}
	if inBackoff(o, c) {
		return fmt.Sprintf("last attempt failed at %s; waiting before retry", c.LastAttempt.Format(time.TimeOnly)), false
	}
	for _, s := range o.Games {
		st, ok := c.Games[s.Key]
		if !ok {
			return s.Key + " is not cached", true
		}
		if age := o.Now.Sub(st.FetchedAt); age >= o.Config.RefreshInterval.Std() || age < 0 {
			return fmt.Sprintf("%s is %s old", s.Key, age.Round(time.Second)), true
		}
	}
	return "cache is fresh", false
}

// shouldConfirm は、通知しそうなときに confirmAge より古いデータを取り直して確かめるかを返す。
func shouldConfirm(o Options, c *cache.Cache, s Snapshot) bool {
	if o.NeedsFresh == nil || o.Now.Sub(s.FetchedAt) < confirmAge || inBackoff(o, c) {
		return false
	}
	return o.NeedsFresh(c, s)
}

// inBackoff は直前の取得に失敗してから、まだ取り直すべきでないかを返す。
func inBackoff(o Options, c *cache.Cache) bool {
	if c.LastError == "" {
		return false
	}
	wait := retryAfterError
	if c.AuthError {
		wait = o.Config.RefreshInterval.Std()
	}
	return o.Now.Sub(c.LastAttempt) < wait
}

// fetchAndRecord は fetchInto で取得し、試みた時刻と結果（失敗なら LastError）をキャッシュに記録する。
func fetchAndRecord(ctx context.Context, o Options, c *cache.Cache, logf func(string, ...any)) {
	c.LastAttempt = o.Now
	err := fetchInto(ctx, o, c, logf)
	c.LastError, c.AuthError = "", false
	if err != nil {
		expired := hoyolab.IsAuthError(err)
		c.LastError = err.Error()
		if expired {
			c.LastError += " (" + ExpiredCookieHint + ")"
		}
		c.AuthError = expired || errors.Is(err, ErrNotLoggedIn)
		logf("fetch: %v", err)
	}
}

// fetchInto は API から取得し、ロールとスタミナをキャッシュに書き込む。
func fetchInto(ctx context.Context, o Options, c *cache.Cache, logf func(string, ...any)) error {
	client, err := o.NewClient(ctx)
	if err != nil {
		return err
	}

	if len(c.Roles) == 0 || o.Now.Sub(c.RolesFetchedAt) >= rolesTTL || o.Force {
		uid, err := client.AccountUID(ctx)
		if err != nil {
			return err
		}
		roles, err := client.Roles(ctx, uid)
		if err != nil {
			return err
		}
		logf("roles: %d roles for account", len(roles))
		c.AccountUID, c.Roles, c.RolesFetchedAt = uid, roles, o.Now
	}

	if c.Games == nil {
		c.Games = map[string]game.Stamina{}
	}
	var errs []error
	for _, s := range o.Games {
		role, err := pickRole(c.Roles, s, o.Config.Games[s.Key].UID)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		st, err := s.Fetch(ctx, client, role, o.Now)
		if err != nil {
			// 認証エラーなら他のゲームも同じ結果になるので、ここでやめる。
			if hoyolab.IsAuthError(err) {
				return err
			}
			errs = append(errs, err)
			continue
		}
		c.Games[s.Key] = st
	}
	return errors.Join(errs...)
}

// pickRole は spec のゲームのロールを選ぶ。uid が空なら最初に見つかったものを使う。
func pickRole(roles []hoyolab.Role, spec game.Spec, uid string) (hoyolab.Role, error) {
	for _, r := range roles {
		if r.GameID == spec.GameID && (uid == "" || r.RoleID == uid) {
			return r, nil
		}
	}
	if uid != "" {
		return hoyolab.Role{}, fmt.Errorf("%s: no role with uid %s (see `apcheck accounts`)", spec.Key, uid)
	}
	return hoyolab.Role{}, fmt.Errorf("%s: no role on this account", spec.Key)
}

func snapshot(o Options, c *cache.Cache, fetched bool) Snapshot {
	s := Snapshot{Fetched: fetched, Now: o.Now, Stale: c.LastError != "", AuthError: c.AuthError}
	if c.LastError != "" {
		s.Err = errors.New(c.LastError)
	}
	for _, spec := range o.Games {
		e := Entry{Spec: spec, Icon: o.Config.Games[spec.Key].Icon}
		if st, ok := c.Games[spec.Key]; ok {
			e.Stamina, e.HasData = st.At(o.Now, spec.Interval), true
			if s.FetchedAt.IsZero() || st.FetchedAt.Before(s.FetchedAt) {
				s.FetchedAt = st.FetchedAt
			}
		}
		s.Entries = append(s.Entries, e)
	}
	return s
}
