package credential

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/zalando/go-keyring"
)

// ErrNotFound は Cookie が保存されていないことを表す。
var ErrNotFound = errors.New("cookie is not saved")

// EnvVar に Cookie が入っていれば、保存先より優先して使う。
const EnvVar = "APCHECK_COOKIE"

// Store は Cookie の保存先。
type Store interface {
	Name() string
	Load(ctx context.Context) (string, error)
	Save(ctx context.Context, cookie string) error
	Delete(ctx context.Context) error
}

// FileStore は Cookie をパーミッション 0600 のファイルに保存する。
type FileStore struct{ Path string }

func (s FileStore) Name() string { return "file" }

func (s FileStore) Load(context.Context) (string, error) {
	b, err := os.ReadFile(s.Path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	cookie := strings.TrimSpace(string(b))
	if cookie == "" {
		return "", ErrNotFound
	}
	return cookie, nil
}

func (s FileStore) Save(_ context.Context, cookie string) error {
	dir := filepath.Dir(s.Path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	// 書きかけのファイルを読まれないよう、一時ファイルに書いてから置き換える。
	tmp, err := os.CreateTemp(dir, ".cookie-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.WriteString(cookie + "\n"); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), s.Path)
}

func (s FileStore) Delete(context.Context) error {
	err := os.Remove(s.Path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

// keyringService と keyringUser は Secret Service に保存するときの属性。
// secret-tool lookup service apcheck username hoyolab で確認できる。
const (
	keyringService = "apcheck"
	keyringUser    = "hoyolab"
)

// keyringTimeout は Secret Service が応答しないときに諦めるまでの時間。
// keyring がロックされていると解除のダイアログで止まるため、Waybar からの呼び出しが詰まらないようにする。
const keyringTimeout = 3 * time.Second

// KeyringStore は Cookie を Secret Service（gnome-keyring など）に保存する。
type KeyringStore struct{}

func (KeyringStore) Name() string { return "keyring" }

func (KeyringStore) Load(ctx context.Context) (string, error) {
	cookie, err := withTimeout(ctx, func() (string, error) { return keyring.Get(keyringService, keyringUser) })
	if errors.Is(err, keyring.ErrNotFound) {
		return "", ErrNotFound
	}
	return cookie, err
}

func (KeyringStore) Save(ctx context.Context, cookie string) error {
	return withTimeoutErr(ctx, func() error { return keyring.Set(keyringService, keyringUser, cookie) })
}

func (KeyringStore) Delete(ctx context.Context) error {
	err := withTimeoutErr(ctx, func() error { return keyring.Delete(keyringService, keyringUser) })
	if errors.Is(err, keyring.ErrNotFound) {
		return nil
	}
	return err
}

// withTimeout は f を keyringTimeout で打ち切る。go-keyring は context を受け取らないため、
// タイムアウトした場合 f の goroutine は D-Bus の応答まで残るが、短命な CLI なので許容する。
func withTimeout[T any](ctx context.Context, f func() (T, error)) (T, error) {
	ctx, cancel := context.WithTimeout(ctx, keyringTimeout)
	defer cancel()
	type result struct {
		v   T
		err error
	}
	ch := make(chan result, 1)
	go func() {
		v, err := f()
		ch <- result{v, err}
	}()
	select {
	case r := <-ch:
		return r.v, r.err
	case <-ctx.Done():
		var zero T
		return zero, fmt.Errorf("keyring: %w", ctx.Err())
	}
}

// withTimeoutErr は値を返さない f を withTimeout で打ち切る。
func withTimeoutErr(ctx context.Context, f func() error) error {
	_, err := withTimeout(ctx, func() (struct{}, error) { return struct{}{}, f() })
	return err
}

// Load は環境変数、ファイル、keyring の順に Cookie を探す。
// ファイルを keyring より先に見るのは、ファイルを選んだ人の環境で keyring に触れない（解除のダイアログを出さない）ため。
func Load(ctx context.Context, file FileStore) (cookie, source string, err error) {
	if v := strings.TrimSpace(os.Getenv(EnvVar)); v != "" {
		return v, "env", nil
	}
	for _, s := range []Store{file, KeyringStore{}} {
		cookie, err := s.Load(ctx)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return "", "", fmt.Errorf("%s: %w", s.Name(), err)
		}
		return cookie, s.Name(), nil
	}
	return "", "", ErrNotFound
}
