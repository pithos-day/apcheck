package cli

import (
	"encoding/json"
	"fmt"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/pithos-day/apcheck/internal/game"
)

func newAccountsCommand(opts *globalOptions) *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "accounts",
		Short: "HoYoLAB アカウントに紐づいたゲームのロールを一覧する",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			e, err := opts.load()
			if err != nil {
				return err
			}
			ctx := cmd.Context()
			c, err := e.client(ctx)
			if err != nil {
				return markAuthError(err)
			}
			uid, err := c.AccountUID(ctx)
			if err != nil {
				return markAuthError(err)
			}
			roles, err := c.Roles(ctx, uid)
			if err != nil {
				return markAuthError(err)
			}

			if asJSON {
				enc := json.NewEncoder(cmd.OutOrStdout())
				enc.SetIndent("", "  ")
				return enc.Encode(roles)
			}
			w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "GAME\tUID\tREGION\tLEVEL\tNICKNAME")
			for _, r := range roles {
				key := "-" // 対応していないゲーム
				if s, ok := game.ByGameID(r.GameID); ok {
					key = s.Key
				}
				fmt.Fprintf(w, "%s\t%s\t%s\t%d\t%s\n", key, r.RoleID, r.Region, r.Level, r.Nickname)
			}
			return w.Flush()
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "JSON で出力する")
	return cmd
}
