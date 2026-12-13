package cli

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/pithos-day/apcheck/internal/credential"
	"github.com/pithos-day/apcheck/internal/hoyolab"
	"github.com/pithos-day/apcheck/internal/tracker"
)

// テスト用に API の向き先を差し替える環境変数。README には書かない。
const (
	envBBSBase = "APCHECK_BBS_BASE"
	envZZZBase = "APCHECK_ZZZ_BASE"
)

func (e *env) fileStore() credential.FileStore {
	return credential.FileStore{Path: e.paths.CookieFile}
}

func newHoyolabClient(cookie string) *hoyolab.Client {
	c := hoyolab.NewClient(cookie)
	if v := os.Getenv(envBBSBase); v != "" {
		c.BBSBase = v
	}
	if v := os.Getenv(envZZZBase); v != "" {
		c.ZZZBase = v
	}
	return c
}

// client は保存された Cookie で HoYoLAB のクライアントを作る。
// Cookie が無ければ tracker.ErrNotLoggedIn を返す。
func (e *env) client(ctx context.Context) (*hoyolab.Client, error) {
	cookie, _, err := credential.Load(ctx, e.fileStore())
	if errors.Is(err, credential.ErrNotFound) {
		return nil, tracker.ErrNotLoggedIn
	}
	if err != nil {
		return nil, err
	}
	return newHoyolabClient(cookie), nil
}

// markAuthError は未ログインと HoYoLAB の認証エラーに exitAuth を付ける。それ以外の err はそのまま返す。
func markAuthError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, tracker.ErrNotLoggedIn) {
		return &codedError{code: exitAuth, err: err}
	}
	if hoyolab.IsAuthError(err) {
		return &codedError{code: exitAuth, err: fmt.Errorf("%w (%s)", err, tracker.ExpiredCookieHint)}
	}
	return err
}
