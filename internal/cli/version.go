package cli

import (
	"fmt"
	"runtime/debug"

	"github.com/spf13/cobra"
)

// version はリリース時に -ldflags "-X github.com/pithos-day/apcheck/internal/cli.version=v1.2.3" で埋め込む。
var version = ""

func resolvedVersion() string {
	if version != "" {
		return version
	}
	// go install で入れた場合はモジュールのバージョンが取れる。
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}

func newVersionCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "バージョンを表示する",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, err := fmt.Fprintln(cmd.OutOrStdout(), "apcheck", resolvedVersion())
			return err
		},
	}
}
