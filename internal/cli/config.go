package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/pithos-day/apcheck/internal/config"
)

// env はサブコマンドが共通で使う、解決済みのパスと設定。
type env struct {
	paths config.Paths
	cfg   config.Config
}

func (o *globalOptions) load() (*env, error) {
	paths, err := config.ResolvePaths(o.configPath)
	if err != nil {
		return nil, err
	}
	cfg, err := config.Load(paths.Config)
	if err != nil {
		return nil, err
	}
	return &env{paths: paths, cfg: cfg}, nil
}

func newConfigCommand(opts *globalOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "設定ファイルを扱う",
	}
	cmd.AddCommand(newConfigInitCommand(opts), newConfigPathCommand(opts))
	return cmd
}

func newConfigInitCommand(opts *globalOptions) *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "init",
		Short: "既定値を書いた設定ファイルを作る",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			paths, err := config.ResolvePaths(opts.configPath)
			if err != nil {
				return err
			}
			if !force {
				if _, err := os.Stat(paths.Config); err == nil {
					return fmt.Errorf("%s already exists (use --force to overwrite)", paths.Config)
				} else if !errors.Is(err, fs.ErrNotExist) {
					return err
				}
			}
			if err := os.MkdirAll(filepath.Dir(paths.Config), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(paths.Config, config.Template, 0o644); err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), paths.Config)
			return nil
		},
	}
	cmd.Flags().BoolVar(&force, "force", false, "既にあるファイルを上書きする")
	return cmd
}

func newConfigPathCommand(opts *globalOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "path",
		Short: "設定・Cookie・キャッシュの場所を表示する",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			paths, err := config.ResolvePaths(opts.configPath)
			if err != nil {
				return err
			}
			w := cmd.OutOrStdout()
			fmt.Fprintf(w, "config  %s\n", paths.Config)
			fmt.Fprintf(w, "cookie  %s（keyring を使えない場合）\n", paths.CookieFile)
			fmt.Fprintf(w, "cache   %s\n", paths.Cache)
			return nil
		},
	}
}
