package notify

import (
	"strings"
	"testing"
	"time"

	"github.com/pithos-day/apcheck/internal/cache"
	"github.com/pithos-day/apcheck/internal/game"
	"github.com/pithos-day/apcheck/internal/tracker"
)

var (
	base = time.Unix(1700000000, 0)
	rule = Rule{Before: []time.Duration{30 * time.Minute, 0}, Grace: time.Hour}
	hsr  = func() game.Spec { s, _ := game.ByKey("hsr"); return s }()
)

// snapshotAt は base に取得したスタミナ（base+recover に満タン）を、now の時点で見た Snapshot を作る。
func snapshotAt(now time.Time, fetchedAt time.Time, current int, recover int64) tracker.Snapshot {
	st := game.Stamina{Current: current, Max: 300, Recover: recover, FetchedAt: fetchedAt}
	return tracker.Snapshot{Now: now, Entries: []tracker.Entry{{Spec: hsr, HasData: true, Stamina: st.At(now, hsr.Interval)}}}
}

func TestPlanSequence(t *testing.T) {
	c := &cache.Cache{}
	// base から 1 時間後に満タンになる。
	at := func(d time.Duration) []Message { return Plan(c, snapshotAt(base.Add(d), base, 290, 3600), rule) }

	if msgs := at(0); len(msgs) != 0 {
		t.Errorf("at 0: %v", msgs)
	}
	msgs := at(30 * time.Minute)
	if len(msgs) != 1 || !strings.Contains(msgs[0].Body, "あと 30 分") {
		t.Errorf("at 30m: %v", msgs)
	}
	if msgs := at(31 * time.Minute); len(msgs) != 0 {
		t.Errorf("at 31m (already sent): %v", msgs)
	}
	msgs = at(time.Hour)
	if len(msgs) != 1 || !strings.Contains(msgs[0].Body, "満タンになりました（300/300）") {
		t.Errorf("at 1h: %v", msgs)
	}
	if msgs := at(2 * time.Hour); len(msgs) != 0 {
		t.Errorf("at 2h (already sent): %v", msgs)
	}
}

func TestPlanSendsOnlyClosestWhenSeveralAreDue(t *testing.T) {
	c := &cache.Cache{}
	msgs := Plan(c, snapshotAt(base.Add(time.Hour+time.Minute), base, 290, 3600), rule)
	if len(msgs) != 1 || !strings.Contains(msgs[0].Body, "満タンになりました") {
		t.Errorf("got %v", msgs)
	}
}

func TestPlanSkipsAfterGrace(t *testing.T) {
	c := &cache.Cache{}
	if msgs := Plan(c, snapshotAt(base.Add(3*time.Hour), base, 290, 3600), rule); len(msgs) != 0 {
		t.Errorf("got %v, want none after grace", msgs)
	}
	if got := len(c.Notified["hsr"].Sent); got != 2 {
		t.Errorf("Sent = %d, want both marked as sent", got)
	}
}

func TestPlanResetsWhenStaminaIsUsed(t *testing.T) {
	c := &cache.Cache{}
	Plan(c, snapshotAt(base.Add(time.Hour), base, 290, 3600), rule) // 満タンを通知済み

	// 2 時間後にスタミナを使って取り直すと、満タン予測時刻が先にずれて新しい周期になる。
	refetch := base.Add(2 * time.Hour)
	if msgs := Plan(c, snapshotAt(refetch, refetch, 200, 36000), rule); len(msgs) != 0 {
		t.Errorf("right after use: %v", msgs)
	}
	full := refetch.Add(36000 * time.Second)
	if msgs := Plan(c, snapshotAt(full, refetch, 200, 36000), rule); len(msgs) != 1 {
		t.Errorf("at the new full time: %v", msgs)
	}
}

func TestPlanToleratesFetchJitter(t *testing.T) {
	c := &cache.Cache{}
	Plan(c, snapshotAt(base.Add(30*time.Minute), base, 290, 3600), rule) // 30 分前を通知済み

	// 取り直すと満タン予測時刻が数秒ずれるが、同じ周期なので 30 分前の通知は繰り返さない。
	refetch := base.Add(31 * time.Minute)
	if msgs := Plan(c, snapshotAt(refetch, refetch, 295, 1743), rule); len(msgs) != 0 {
		t.Errorf("got %v", msgs)
	}
}

func TestDueDoesNotModifyCache(t *testing.T) {
	c := &cache.Cache{}
	s := snapshotAt(base.Add(30*time.Minute), base, 290, 3600)
	if !Due(c, s, rule) {
		t.Fatal("Due = false, want true")
	}
	if len(c.Notified) != 0 {
		t.Errorf("Due modified the cache: %+v", c.Notified)
	}
}

func TestFormatBefore(t *testing.T) {
	tests := map[time.Duration]string{30 * time.Minute: "30 分", time.Hour: "1 時間", 90 * time.Minute: "1 時間 30 分"}
	for in, want := range tests {
		if got := formatBefore(in); got != want {
			t.Errorf("formatBefore(%s) = %q, want %q", in, got, want)
		}
	}
}

func TestPlanDoesNotRepeatWhileFull(t *testing.T) {
	c := &cache.Cache{}
	Plan(c, snapshotAt(base.Add(time.Hour), base, 290, 3600), rule) // 満タンを通知済み

	// 満タンのまま 30 分ごとに取り直しても、満タンの通知を繰り返さない。
	for i := 1; i <= 3; i++ {
		refetch := base.Add(time.Hour + time.Duration(i)*30*time.Minute)
		if msgs := Plan(c, snapshotAt(refetch, refetch, 300, 0), rule); len(msgs) != 0 {
			t.Errorf("refetch %d: %v", i, msgs)
		}
	}
}

func TestPlanNotifiesWhenAlreadyFullOnFirstFetch(t *testing.T) {
	c := &cache.Cache{}
	if msgs := Plan(c, snapshotAt(base, base, 300, 0), rule); len(msgs) != 1 {
		t.Errorf("got %v, want one full notification", msgs)
	}
}
