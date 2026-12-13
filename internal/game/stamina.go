package game

import "time"

// Stamina はある時点で取得したスタミナ。
type Stamina struct {
	Current   int       `json:"current"`
	Max       int       `json:"max"`
	Recover   int64     `json:"recover_seconds"` // 取得時点から満タンまでの残り秒数
	FetchedAt time.Time `json:"fetched_at"`

	// fullAt は At で補間したときに、取得時のデータから求めた満タンの時刻を持つ。
	// 補間後の Recover は t 時点の残りなので、FetchedAt に足しても満タンの時刻にならないため。
	fullAt time.Time
}

// FullAt は満タンになる（なった）時刻を返す。取得時点で満タンなら取得時刻を返す。
func (s Stamina) FullAt() time.Time {
	if !s.fullAt.IsZero() {
		return s.fullAt
	}
	return s.FetchedAt.Add(time.Duration(s.Recover) * time.Second)
}

// At は取得時点からの経過を反映した、時刻 t でのスタミナを返す。
// 返り値の Recover は t 時点での満タンまでの残り秒数になる。FetchedAt と FullAt は変わらない。
//
// 回復した回数は経過時間を回復間隔で割るのではなく、満タンまでの残り回数
// ceil(残り秒 / 回復間隔) が取得時からいくつ減ったかで数える。
// こうすると、取得時点で次の 1 回復までの途中にいた分も反映される。
func (s Stamina) At(t time.Time, interval time.Duration) Stamina {
	elapsed := int64(t.Sub(s.FetchedAt) / time.Second)
	remaining := max(s.Recover-max(elapsed, 0), 0)

	projected := s.Current
	// 上限を超えている（アイテムで回復した）場合や、取得時点で満タンの場合は自然回復しない。
	if s.Current < s.Max && interval > 0 {
		step := int64(interval / time.Second)
		stepsLeft := func(sec int64) int64 { return (sec + step - 1) / step }
		gained := int(stepsLeft(s.Recover) - stepsLeft(remaining))
		projected = min(s.Current+gained, s.Max)
	}
	return Stamina{Current: projected, Max: s.Max, Recover: remaining, FetchedAt: s.FetchedAt, fullAt: s.FullAt()}
}
