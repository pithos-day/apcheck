package game

import (
	"testing"
	"time"
)

func TestStaminaAt(t *testing.T) {
	base := time.Unix(1700000000, 0)
	const interval = 6 * time.Minute
	tests := []struct {
		name        string
		s           Stamina
		elapsed     time.Duration
		wantCurrent int
		wantRecover int64
	}{
		{
			name:        "just fetched",
			s:           Stamina{Current: 290, Max: 300, Recover: 3600},
			wantCurrent: 290, wantRecover: 3600,
		},
		{
			// 残り 3500 秒は 9.7 回分なので、次の 1 回復は 260 秒後に来る。
			name:        "partial progress at fetch time",
			s:           Stamina{Current: 290, Max: 300, Recover: 3500},
			elapsed:     260 * time.Second,
			wantCurrent: 291, wantRecover: 3240,
		},
		{
			name:        "just before the next step",
			s:           Stamina{Current: 290, Max: 300, Recover: 3500},
			elapsed:     259 * time.Second,
			wantCurrent: 290, wantRecover: 3241,
		},
		{
			name:        "one interval later",
			s:           Stamina{Current: 290, Max: 300, Recover: 3600},
			elapsed:     interval,
			wantCurrent: 291, wantRecover: 3240,
		},
		{
			name:        "becomes full",
			s:           Stamina{Current: 290, Max: 300, Recover: 3600},
			elapsed:     2 * time.Hour,
			wantCurrent: 300, wantRecover: 0,
		},
		{
			name:        "full at fetch time",
			s:           Stamina{Current: 300, Max: 300, Recover: 0},
			elapsed:     time.Hour,
			wantCurrent: 300, wantRecover: 0,
		},
		{
			name:        "over max does not regenerate",
			s:           Stamina{Current: 320, Max: 300, Recover: 0},
			elapsed:     time.Hour,
			wantCurrent: 320, wantRecover: 0,
		},
		{
			name:        "recover time inconsistent with current",
			s:           Stamina{Current: 299, Max: 300, Recover: 0},
			wantCurrent: 299, wantRecover: 0,
		},
		{
			name:        "clock went backwards",
			s:           Stamina{Current: 290, Max: 300, Recover: 3600},
			elapsed:     -time.Hour,
			wantCurrent: 290, wantRecover: 3600,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.s.FetchedAt = base
			got := tt.s.At(base.Add(tt.elapsed), interval)
			if got.Current != tt.wantCurrent {
				t.Errorf("Current = %d, want %d", got.Current, tt.wantCurrent)
			}
			if got.Recover != tt.wantRecover {
				t.Errorf("Recover = %d, want %d", got.Recover, tt.wantRecover)
			}
			if !got.FullAt().Equal(tt.s.FullAt()) {
				t.Errorf("FullAt = %s, want %s (unchanged by At)", got.FullAt(), tt.s.FullAt())
			}
		})
	}
}
