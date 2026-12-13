// Package render は tracker.Snapshot を Waybar の JSON、表、JSON に整形する。
package render

import (
	"fmt"
	"time"

	"github.com/pithos-day/apcheck/internal/tracker"
)

// View はテンプレートに渡す値。設定ファイルの waybar.text / waybar.tooltip から参照する。
type View struct {
	Games     []GameView
	FetchedAt string // 最後に取得した時刻（15:04:05）。未取得なら "-"
	Stale     bool   // 直近の取得に失敗している
	Error     string // 直近の取得の失敗の内容
}

// GameView は 1 つのゲームの表示用の値。
type GameView struct {
	Key      string // gi / hsr / zzz
	Name     string
	Icon     string
	Current  string // 未取得なら "--"
	Max      string
	FullIn   string // 満タンまでの残り（01h18m）。満タンなら "-"
	FullAt   string // 満タンになる時刻（17:32）。満タンなら "full"
	Full     bool
	NearFull bool // near_full_ratio 以上
	HasData  bool
	Percent  int // 上限に対する割合
}

// NewView は s から表示用の値を作る。
func NewView(s tracker.Snapshot, nearFullRatio float64) View {
	v := View{FetchedAt: "-", Stale: s.Stale}
	if !s.FetchedAt.IsZero() {
		v.FetchedAt = s.FetchedAt.Local().Format("15:04:05")
	}
	if s.Err != nil {
		v.Error = s.Err.Error()
	}
	for _, e := range s.Entries {
		g := GameView{Key: e.Spec.Key, Name: e.Spec.Name, Icon: e.Icon, Current: "--", Max: "--", FullIn: "-", FullAt: "-"}
		if e.HasData {
			st := e.Stamina
			g.HasData = true
			g.Current, g.Max = fmt.Sprint(st.Current), fmt.Sprint(st.Max)
			g.Full = st.Current >= st.Max
			if st.Max > 0 {
				g.Percent = min(st.Current*100/st.Max, 100)
				g.NearFull = float64(st.Current) >= float64(st.Max)*nearFullRatio
			}
			if g.Full {
				g.FullAt = "full"
			} else {
				g.FullIn = FormatDuration(st.Recover)
				g.FullAt = formatClock(st.FullAt(), s.Now)
			}
		}
		v.Games = append(v.Games, g)
	}
	return v
}

// FormatDuration は秒数を "01h18m" の形にする。端数の秒は切り捨てる。
func FormatDuration(seconds int64) string {
	seconds = max(seconds, 0)
	return fmt.Sprintf("%02dh%02dm", seconds/3600, seconds%3600/60)
}

// formatClock は t を、now と同じ日なら "15:04"、違う日なら "01/02 15:04" にする。
func formatClock(t, now time.Time) string {
	t, now = t.Local(), now.Local()
	if t.YearDay() == now.YearDay() && t.Year() == now.Year() {
		return t.Format("15:04")
	}
	return t.Format("01/02 15:04")
}
