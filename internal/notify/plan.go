// Package notify はスタミナが満タンに近づいたときのデスクトップ通知を扱う。
package notify

import (
	"fmt"
	"slices"
	"time"

	"github.com/pithos-day/apcheck/internal/cache"
	"github.com/pithos-day/apcheck/internal/tracker"
)

// sameCycleTolerance は、満タン予測時刻がこれ以内のずれなら同じ回復の周期とみなす幅。
// 取得のたびに API の残り秒数と取得時刻の端数で数秒ずれるため。
// スタミナを使えば予測時刻は回復間隔（6 分以上）ずつ後ろにずれるので、それより小さくする。
const sameCycleTolerance = 2 * time.Minute

// Message は送る通知。
type Message struct {
	Key   string // ゲームの Key。通知の置き換えに使う
	Title string
	Body  string
}

// Rule は通知の条件。設定ファイルの [notify] から作る。
type Rule struct {
	Before []time.Duration // 満タンまでの残りがこの値になったら通知する
	Grace  time.Duration   // 通知すべき時刻からこれ以上たっていたら送らない
}

// Plan は s から今送るべき通知を決め、c.Notified に送った記録を残す。
// 送るべき時刻を grace より過ぎたものは、送らずに送ったことにする（スリープ明けにまとめて届かないように）。
func Plan(c *cache.Cache, s tracker.Snapshot, r Rule) []Message {
	if c.Notified == nil {
		c.Notified = map[string]cache.Notified{}
	}
	var msgs []Message
	for _, e := range s.Entries {
		if !e.HasData {
			continue
		}
		key := e.Spec.Key
		fullAt := e.Stamina.FullAt()
		rec := c.Notified[key]
		if newCycle(rec, e, fullAt, s.Now) {
			rec = cache.Notified{FullAt: fullAt}
		}

		// 同時に複数の条件を満たしたら、満タンに一番近いものだけ送る。
		var due []time.Duration
		for _, b := range r.Before {
			if slices.Contains(rec.Sent, b) {
				continue
			}
			at := fullAt.Add(-b)
			if s.Now.Before(at) {
				continue
			}
			rec.Sent = append(rec.Sent, b)
			if s.Now.Sub(at) <= r.Grace {
				due = append(due, b)
			}
		}
		c.Notified[key] = rec
		if len(due) > 0 {
			msgs = append(msgs, message(e, slices.Min(due)))
		}
	}
	return msgs
}

// Due は、c.Notified をまだ更新していない時点で、通知すべきものがあるかを返す。
// 通知の前に API から取り直して確かめるかの判断に使う。
func Due(c *cache.Cache, s tracker.Snapshot, r Rule) bool {
	clone := cache.Cache{Notified: map[string]cache.Notified{}}
	for k, v := range c.Notified {
		clone.Notified[k] = cache.Notified{FullAt: v.FullAt, Sent: slices.Clone(v.Sent)}
	}
	return len(Plan(&clone, s, r)) > 0
}

// newCycle は、記録している通知と今の満タン予測時刻が別の回復の周期かを返す。
func newCycle(rec cache.Notified, e tracker.Entry, fullAt, now time.Time) bool {
	if rec.FullAt.IsZero() {
		return true
	}
	// 満タンのまま取り直すと、満タンの時刻は取得時刻になって毎回ずれる。
	// 前の周期で既に満タンになっていたなら、同じ周期が続いているとみなす。
	if e.Stamina.Current >= e.Stamina.Max && !rec.FullAt.After(now) {
		return false
	}
	return absDuration(rec.FullAt.Sub(fullAt)) > sameCycleTolerance
}

func message(e tracker.Entry, before time.Duration) Message {
	st := e.Stamina
	m := Message{Key: e.Spec.Key, Title: e.Spec.Name}
	if before == 0 {
		m.Body = fmt.Sprintf("スタミナが満タンになりました（%d/%d）", st.Current, st.Max)
	} else {
		m.Body = fmt.Sprintf("あと %s でスタミナが満タンになります（%d/%d）", formatBefore(before), st.Current, st.Max)
	}
	return m
}

func formatBefore(d time.Duration) string {
	h, m := int(d.Hours()), int(d.Minutes())%60
	switch {
	case h > 0 && m > 0:
		return fmt.Sprintf("%d 時間 %d 分", h, m)
	case h > 0:
		return fmt.Sprintf("%d 時間", h)
	default:
		return fmt.Sprintf("%d 分", m)
	}
}

func absDuration(d time.Duration) time.Duration {
	if d < 0 {
		return -d
	}
	return d
}
