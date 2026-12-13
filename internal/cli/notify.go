package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/pithos-day/apcheck/internal/cache"
	"github.com/pithos-day/apcheck/internal/notify"
	"github.com/pithos-day/apcheck/internal/tracker"
)

// newSender はテストで差し替える。
var newSender = func() notify.Sender { return notify.NotifySend{} }

// withNotify は tracker に通知の判定と送信を組み込む。
func withNotify(e *env, stderr io.Writer) func(*tracker.Options) {
	rule := notify.Rule{Before: e.cfg.Notify.BeforeDurations(), Grace: e.cfg.Notify.Grace.Std()}
	sender := newSender()
	return func(o *tracker.Options) {
		o.NeedsFresh = func(c *cache.Cache, s tracker.Snapshot) bool { return notify.Due(c, s, rule) }
		o.AfterUpdate = func(ctx context.Context, c *cache.Cache, s tracker.Snapshot) {
			for _, m := range notify.Plan(c, s, rule) {
				if err := sender.Send(ctx, m); err != nil {
					fmt.Fprintln(stderr, "apcheck:", err)
				}
			}
		}
	}
}

func newNotifyCommand(opts *globalOptions) *cobra.Command {
	var test bool
	cmd := &cobra.Command{
		Use:   "notify",
		Short: "満タンが近ければデスクトップ通知を送る",
		Long: `満タンが近ければデスクトップ通知を送る。

notify.enabled = true なら waybar サブコマンドが同じ判定をするので、普段は使わなくてよい。
Waybar を使わずに cron などから定期的に呼ぶときに使う。notify.enabled に関係なく通知する。`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if test {
				return newSender().Send(cmd.Context(), notify.Message{Key: "test", Title: "apcheck", Body: "通知のテストです"})
			}
			e, err := opts.load()
			if err != nil {
				return err
			}
			s, err := opts.update(cmd.Context(), e, cmd.ErrOrStderr(), useCache, withNotify(e, cmd.ErrOrStderr()))
			if err != nil {
				return err
			}
			if s.AuthError {
				return &codedError{code: exitAuth, err: s.Err}
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&test, "test", false, "テスト用の通知を 1 つ送って終わる")
	return cmd
}
