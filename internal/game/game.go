// Package game はゲームごとの違い（エンドポイント、回復間隔、レスポンスの形）をまとめる。
package game

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/pithos-day/apcheck/internal/hoyolab"
)

// Spec は 1 つのゲームの定義。
type Spec struct {
	Key      string        // 設定や --game で使う短い名前
	GameID   int           // getGameRecordCard の game_id
	Name     string        // 表示名
	Interval time.Duration // スタミナが 1 回復する間隔
	fetch    func(ctx context.Context, c *hoyolab.Client, r hoyolab.Role) (Stamina, error)
}

// Fetch は role のスタミナを取得する。FetchedAt には now を入れる。
func (s Spec) Fetch(ctx context.Context, c *hoyolab.Client, r hoyolab.Role, now time.Time) (Stamina, error) {
	st, err := s.fetch(ctx, c, r)
	if err != nil {
		return Stamina{}, fmt.Errorf("%s: %w", s.Key, err)
	}
	// data が null やフィールド名の変更で空だと 0/0 になり、満タンと誤判定して通知してしまう。
	if st.Max <= 0 {
		return Stamina{}, fmt.Errorf("%s: response has no max stamina (API format may have changed)", s.Key)
	}
	st.FetchedAt = now
	return st, nil
}

var specs = []Spec{
	{Key: "gi", GameID: 2, Name: "原神", Interval: 8 * time.Minute, fetch: fetchGI},
	{Key: "hsr", GameID: 6, Name: "崩壊：スターレイル", Interval: 6 * time.Minute, fetch: fetchHSR},
	{Key: "zzz", GameID: 8, Name: "ゼンレスゾーンゼロ", Interval: 6 * time.Minute, fetch: fetchZZZ},
}

// All は対応しているゲームを決まった順で返す。
func All() []Spec { return specs }

// ByKey は Key からゲームを探す。
func ByKey(key string) (Spec, bool) {
	for _, s := range specs {
		if s.Key == strings.ToLower(key) {
			return s, true
		}
	}
	return Spec{}, false
}

// ByGameID は game_id からゲームを探す。
func ByGameID(id int) (Spec, bool) {
	for _, s := range specs {
		if s.GameID == id {
			return s, true
		}
	}
	return Spec{}, false
}

func roleQuery(r hoyolab.Role) string {
	return url.Values{"role_id": {r.RoleID}, "server": {r.Region}}.Encode()
}

// flexInt は数値でも数字の文字列でも受け付ける。
// 原神の resin_recovery_time や ゼンゼロの *_ts のように、文字列で返る数値があるため。
type flexInt int64

func (f *flexInt) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	if s == "" || s == "null" {
		*f = 0
		return nil
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return fmt.Errorf("flexInt: %w", err)
	}
	*f = flexInt(n)
	return nil
}

var _ json.Unmarshaler = (*flexInt)(nil)

func fetchGI(ctx context.Context, c *hoyolab.Client, r hoyolab.Role) (Stamina, error) {
	var note struct {
		Current flexInt `json:"current_resin"`
		Max     flexInt `json:"max_resin"`
		Recover flexInt `json:"resin_recovery_time"`
	}
	if err := c.Get(ctx, c.BBSBase+"/game_record/genshin/api/dailyNote?"+roleQuery(r), &note); err != nil {
		return Stamina{}, err
	}
	return Stamina{Current: int(note.Current), Max: int(note.Max), Recover: int64(note.Recover)}, nil
}

func fetchHSR(ctx context.Context, c *hoyolab.Client, r hoyolab.Role) (Stamina, error) {
	var note struct {
		Current flexInt `json:"current_stamina"`
		Max     flexInt `json:"max_stamina"`
		Recover flexInt `json:"stamina_recover_time"`
	}
	if err := c.Get(ctx, c.BBSBase+"/game_record/hkrpg/api/note?"+roleQuery(r), &note); err != nil {
		return Stamina{}, err
	}
	return Stamina{Current: int(note.Current), Max: int(note.Max), Recover: int64(note.Recover)}, nil
}

func fetchZZZ(ctx context.Context, c *hoyolab.Client, r hoyolab.Role) (Stamina, error) {
	var note struct {
		Energy struct {
			Progress struct {
				Current flexInt `json:"current"`
				Max     flexInt `json:"max"`
			} `json:"progress"`
			Restore flexInt `json:"restore"`
		} `json:"energy"`
	}
	if err := c.Get(ctx, c.ZZZBase+"/event/game_record_zzz/api/zzz/note?"+roleQuery(r), &note); err != nil {
		return Stamina{}, err
	}
	e := note.Energy
	return Stamina{Current: int(e.Progress.Current), Max: int(e.Progress.Max), Recover: int64(e.Restore)}, nil
}
