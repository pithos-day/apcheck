package render

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/pithos-day/apcheck/internal/tracker"
)

// Table は s をターミナル向けの表にする。
func Table(w io.Writer, s tracker.Snapshot, nearFullRatio float64) error {
	v := NewView(s, nearFullRatio)
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "GAME\tSTAMINA\tFULL IN\tFULL AT")
	for _, g := range v.Games {
		stamina := "--"
		if g.HasData {
			stamina = g.Current + "/" + g.Max
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", g.Key, stamina, g.FullIn, g.FullAt)
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	if !s.FetchedAt.IsZero() {
		ago := s.Now.Sub(s.FetchedAt).Truncate(time.Minute)
		_, err := fmt.Fprintf(w, "\nlast fetch: %s (%s ago)\n", v.FetchedAt, shortDuration(ago))
		return err
	}
	return nil
}

// shortDuration は分単位に丸めた d を "1h4m" の形にする。
func shortDuration(d time.Duration) string {
	if d < time.Minute {
		return "0m"
	}
	return strings.TrimSuffix(d.String(), "0s") // "1h4m0s" -> "1h4m"
}

// statusJSON は status --json の出力。スクリプトから使うので、表示用ではなく数値と RFC 3339 の時刻で持つ。
type statusJSON struct {
	FetchedAt *time.Time `json:"fetched_at"`
	Stale     bool       `json:"stale"`
	Error     string     `json:"error,omitempty"`
	Games     []gameJSON `json:"games"`
}

type gameJSON struct {
	Key            string     `json:"key"`
	Name           string     `json:"name"`
	HasData        bool       `json:"has_data"`
	Current        int        `json:"current"`
	Max            int        `json:"max"`
	RecoverSeconds int64      `json:"recover_seconds"`
	FullAt         *time.Time `json:"full_at"`
}

// JSON は s をスクリプト向けの JSON にする。
func JSON(w io.Writer, s tracker.Snapshot) error {
	out := statusJSON{Stale: s.Stale, Games: []gameJSON{}}
	if !s.FetchedAt.IsZero() {
		t := s.FetchedAt
		out.FetchedAt = &t
	}
	if s.Err != nil {
		out.Error = s.Err.Error()
	}
	for _, e := range s.Entries {
		g := gameJSON{Key: e.Spec.Key, Name: e.Spec.Name, HasData: e.HasData}
		if e.HasData {
			st := e.Stamina
			full := st.FullAt()
			g.Current, g.Max, g.RecoverSeconds, g.FullAt = st.Current, st.Max, st.Recover, &full
		}
		out.Games = append(out.Games, g)
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}
