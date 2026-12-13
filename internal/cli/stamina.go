package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/spf13/cobra"

	"github.com/pithos-day/apcheck/internal/hoyolab"
	"github.com/pithos-day/apcheck/internal/render"
	"github.com/pithos-day/apcheck/internal/tracker"
)

// update は設定に従ってスタミナを取得・計算する。
// extra で tracker.Options を追加で変更できる（通知の組み込みなど）。
func (o *globalOptions) update(ctx context.Context, e *env, stderr io.Writer, force bool, extra ...func(*tracker.Options)) (tracker.Snapshot, error) {
	specs, err := e.cfg.Enabled(o.games)
	if err != nil {
		return tracker.Snapshot{}, &codedError{code: exitUsage, err: err}
	}
	opts := tracker.Options{
		Paths:  e.paths,
		Config: e.cfg,
		Games:  specs,
		Force:  force,
		// キャッシュや status --json に秒未満の端数を残さない。
		Now: time.Now().Truncate(time.Second),
		NewClient: func(ctx context.Context) (*hoyolab.Client, error) {
			c, err := e.client(ctx)
			if errors.Is(err, errNotLoggedIn) {
				return nil, tracker.ErrNotLoggedIn
			}
			return c, err
		},
	}
	if o.verbose {
		opts.Logf = func(format string, args ...any) { fmt.Fprintf(stderr, "apcheck: "+format+"\n", args...) }
	}
	for _, f := range extra {
		f(&opts)
	}
	return tracker.Update(ctx, opts), nil
}

// snapshotError は status / refresh の終了コードを決める。
// データを表示できていれば、認証エラー以外の失敗は警告にとどめる。
func snapshotError(s tracker.Snapshot, stderr io.Writer) error {
	if s.Err == nil {
		return nil
	}
	if s.AuthError {
		return &codedError{code: exitAuth, err: s.Err}
	}
	if !s.Usable() {
		return s.Err
	}
	fmt.Fprintln(stderr, "apcheck: warning: showing cached data:", s.Err)
	return nil
}

func newWaybarCommand(opts *globalOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "waybar",
		Short: "Waybar の custom モジュール用の JSON を 1 行出力する",
		Long: `Waybar の custom モジュール用の JSON を 1 行出力する。

Waybar に表示を消されないよう、エラーでも終了コード 0 で JSON を出す。
キャッシュが refresh_interval より新しければ HoYoLAB には問い合わせない。
notify.enabled = true なら、満タンが近いときにデスクトップ通知も送る。`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			w := cmd.OutOrStdout()
			e, err := opts.load()
			if err != nil {
				return render.WriteWaybar(w, render.WaybarError("config error", err.Error()))
			}
			var extra []func(*tracker.Options)
			if e.cfg.Notify.Enabled {
				extra = append(extra, withNotify(e, cmd.ErrOrStderr()))
			}
			s, err := opts.update(cmd.Context(), e, cmd.ErrOrStderr(), false, extra...)
			if err != nil {
				return render.WriteWaybar(w, render.WaybarError("config error", err.Error()))
			}
			tmpl := render.WaybarTemplates{Text: e.cfg.Waybar.Text, Tooltip: e.cfg.Waybar.Tooltip}
			return render.WriteWaybar(w, render.Waybar(s, tmpl, e.cfg.NearFullRatio))
		},
	}
}

func newStatusCommand(opts *globalOptions) *cobra.Command {
	var asJSON, refresh bool
	cmd := &cobra.Command{
		Use:   "status",
		Short: "スタミナを表で表示する",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			e, err := opts.load()
			if err != nil {
				return err
			}
			s, err := opts.update(cmd.Context(), e, cmd.ErrOrStderr(), refresh)
			if err != nil {
				return err
			}
			if s.Usable() || asJSON {
				if err := printSnapshot(cmd.OutOrStdout(), s, asJSON, e.cfg.NearFullRatio); err != nil {
					return err
				}
			}
			return snapshotError(s, cmd.ErrOrStderr())
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "JSON で出力する")
	cmd.Flags().BoolVar(&refresh, "refresh", false, "キャッシュを無視して取得する")
	return cmd
}

func newRefreshCommand(opts *globalOptions) *cobra.Command {
	var signal int
	cmd := &cobra.Command{
		Use:   "refresh",
		Short: "キャッシュを無視して取得し、キャッシュを更新する",
		Long: `キャッシュを無視して取得し、キャッシュを更新する。

--signal を付けると、取得のあとに Waybar へ SIGRTMIN+N を送り、表示をすぐに更新させる。
Waybar の設定の "signal" と同じ N を渡す。`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if signal < 0 || signal > maxWaybarSignal {
				return &codedError{code: exitUsage, err: fmt.Errorf("--signal must be between 0 (off) and %d", maxWaybarSignal)}
			}
			e, err := opts.load()
			if err != nil {
				return err
			}
			s, err := opts.update(cmd.Context(), e, cmd.ErrOrStderr(), true)
			if err != nil {
				return err
			}
			if s.Usable() {
				if err := render.Table(cmd.OutOrStdout(), s, e.cfg.NearFullRatio); err != nil {
					return err
				}
			}
			// 失敗した場合も、Waybar に失敗の表示へ切り替えさせるためにシグナルは送る。
			if signal > 0 {
				if err := signalWaybar(signal); err != nil {
					fmt.Fprintln(cmd.ErrOrStderr(), "apcheck: signal waybar:", err)
				}
			}
			return snapshotError(s, cmd.ErrOrStderr())
		},
	}
	cmd.Flags().IntVar(&signal, "signal", 0, "取得のあとに Waybar へ SIGRTMIN+N を送る")
	return cmd
}

func printSnapshot(w io.Writer, s tracker.Snapshot, asJSON bool, nearFullRatio float64) error {
	if asJSON {
		return render.JSON(w, s)
	}
	return render.Table(w, s, nearFullRatio)
}
