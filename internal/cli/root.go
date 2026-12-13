// Package cli は apcheck のサブコマンドを定義する。
package cli

import (
	"errors"
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

// 終了コード。waybar サブコマンドは Waybar に表示を消されないよう、常に exitOK で終わる。
const (
	exitOK    = 0
	exitError = 1 // 一般的なエラー
	exitUsage = 2 // 引数の誤り
	exitAuth  = 3 // Cookie が無い、または期限切れ
)

// codedError は終了コードを持たせる。
type codedError struct {
	code int
	err  error
}

func (e *codedError) Error() string { return e.err.Error() }
func (e *codedError) Unwrap() error { return e.err }

// globalOptions は全サブコマンドに共通のフラグ。
type globalOptions struct {
	configPath string
	games      []string
	verbose    bool
}

func newRootCommand(stdout, stderr io.Writer) *cobra.Command {
	opts := &globalOptions{}
	root := &cobra.Command{
		Use:           "apcheck",
		Short:         "HoYoverse のゲームのスタミナを確認する",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return &codedError{code: exitUsage, err: err}
	})

	pf := root.PersistentFlags()
	pf.StringVarP(&opts.configPath, "config", "c", "", "設定ファイルのパス（既定: $XDG_CONFIG_HOME/apcheck/config.toml）")
	pf.StringSliceVarP(&opts.games, "game", "g", nil, "対象のゲームを上書きする（gi,hsr,zzz）")
	pf.BoolVarP(&opts.verbose, "verbose", "v", false, "HTTP リクエストとキャッシュの判定を stderr に出す")

	root.AddCommand(
		newWaybarCommand(opts),
		newStatusCommand(opts),
		newRefreshCommand(opts),
		newNotifyCommand(opts),
		newLoginCommand(opts),
		newLogoutCommand(opts),
		newAccountsCommand(opts),
		newConfigCommand(opts),
		newVersionCommand(),
	)
	return root
}

// Execute は args を解釈してサブコマンドを実行し、終了コードを返す。
func Execute(args []string, stdout, stderr io.Writer) int {
	return executeCommand(newRootCommand(stdout, stderr), args, stderr)
}

func executeCommand(root *cobra.Command, args []string, stderr io.Writer) int {
	root.SetArgs(args)
	err := root.Execute()
	if err == nil {
		return exitOK
	}
	fmt.Fprintln(stderr, "apcheck:", err)
	var ce *codedError
	if errors.As(err, &ce) {
		return ce.code
	}
	// cobra は未知のサブコマンドや引数の数の誤りを素のエラーで返す。
	if isUsageError(err) {
		return exitUsage
	}
	return exitError
}
