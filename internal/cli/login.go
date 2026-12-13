package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/pithos-day/apcheck/internal/credential"
)

func newLoginCommand(opts *globalOptions) *cobra.Command {
	var fromStdin bool
	var storeName string
	cmd := &cobra.Command{
		Use:   "login",
		Short: "HoYoLAB の Cookie を確認して保存する",
		Long: `HoYoLAB の Cookie を確認して保存する。

ブラウザで https://www.hoyolab.com にログインし、開発者ツールで Cookie をコピーして貼り付ける。
保存するのは認証に要るキー（ltoken / ltuid / ltoken_v2 / ltuid_v2 / ltmid_v2）だけ。`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if storeName != "keyring" && storeName != "file" {
				return &codedError{code: exitUsage, err: fmt.Errorf("--store must be keyring or file, got %q", storeName)}
			}
			e, err := opts.load()
			if err != nil {
				return err
			}
			raw, err := readCookie(cmd, fromStdin)
			if err != nil {
				return err
			}
			cookie, err := credential.Normalize(raw)
			if err != nil {
				return &codedError{code: exitUsage, err: err}
			}

			ctx := cmd.Context()
			uid, err := newHoyolabClient(cookie).AccountUID(ctx)
			if err != nil {
				return classify(err)
			}

			used, err := saveCookie(ctx, e, storeName, cookie)
			if err != nil {
				return err
			}
			// 前のアカウントのロールや値が残らないようにする。
			if err := os.Remove(e.paths.Cache); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "logged in as HoYoLAB uid %s (saved to %s)\n", uid, used)
			return nil
		},
	}
	cmd.Flags().BoolVar(&fromStdin, "stdin", false, "Cookie を標準入力から読む")
	cmd.Flags().StringVar(&storeName, "store", "keyring", "保存先（keyring / file）。keyring を使えない場合は file にする")
	return cmd
}

// readCookie は端末なら入力を表示せずに、それ以外は標準入力から 1 行読む。
func readCookie(cmd *cobra.Command, fromStdin bool) (string, error) {
	in := cmd.InOrStdin()
	if f, ok := in.(*os.File); ok && !fromStdin && term.IsTerminal(int(f.Fd())) {
		fmt.Fprint(cmd.ErrOrStderr(), "Cookie: ")
		b, err := term.ReadPassword(int(f.Fd()))
		fmt.Fprintln(cmd.ErrOrStderr())
		return string(b), err
	}
	line, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	if strings.TrimSpace(line) == "" {
		return "", &codedError{code: exitUsage, err: errors.New("no cookie given")}
	}
	return line, nil
}

// saveCookie は指定の保存先に Cookie を書き、もう一方の保存先からは消す。
// 古い Cookie がファイルに残ると、keyring より先に読まれてしまうため。
func saveCookie(ctx context.Context, e *env, storeName, cookie string) (string, error) {
	file := e.fileStore()
	if storeName == "keyring" {
		err := credential.KeyringStore{}.Save(ctx, cookie)
		if err == nil {
			return "keyring", file.Delete(ctx)
		}
		fmt.Fprintf(os.Stderr, "apcheck: keyring is unavailable (%v); falling back to %s\n", err, file.Path)
	}
	if err := file.Save(ctx, cookie); err != nil {
		return "", err
	}
	// keyring が応答しない環境でもログインできるよう、keyring からの削除の失敗は無視する。
	_ = credential.KeyringStore{}.Delete(ctx)
	return file.Path, nil
}

func newLogoutCommand(opts *globalOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "保存した Cookie とキャッシュを消す",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			e, err := opts.load()
			if err != nil {
				return err
			}
			ctx := cmd.Context()
			errs := []error{
				e.fileStore().Delete(ctx),
				credential.KeyringStore{}.Delete(ctx),
			}
			if err := os.Remove(e.paths.Cache); err != nil && !errors.Is(err, fs.ErrNotExist) {
				errs = append(errs, err)
			}
			return errors.Join(errs...)
		},
	}
}
