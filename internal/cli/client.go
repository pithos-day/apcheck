package cli

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/pithos-day/apcheck/internal/credential"
	"github.com/pithos-day/apcheck/internal/hoyolab"
)

// テスト用に API の向き先を差し替える環境変数。README には書かない。
const (
	envBBSBase = "APCHECK_BBS_BASE"
	envZZZBase = "APCHECK_ZZZ_BASE"
)

// errNotLoggedIn は Cookie が保存されていないことを表す。
var errNotLoggedIn = &codedError{code: exitAuth, err: errors.New("not logged in (run `apcheck login`)")}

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
func (e *env) client(ctx context.Context) (*hoyolab.Client, error) {
	cookie, _, err := credential.Load(ctx, e.fileStore())
	if errors.Is(err, credential.ErrNotFound) {
		return nil, errNotLoggedIn
	}
	if err != nil {
		return nil, err
	}
	return newHoyolabClient(cookie), nil
}

// classify は HoYoLAB の認証エラーを exitAuth に変える。
func classify(err error) error {
	if err == nil {
		return nil
	}
	if hoyolab.IsAuthError(err) {
		return &codedError{code: exitAuth, err: fmt.Errorf("%w (cookie may have expired; run `apcheck login`)", err)}
	}
	return err
}
