// Package cache は取得結果をファイルに保存し、複数プロセスからの更新を flock で排他する。
package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/gofrs/flock"

	"github.com/pithos-day/apcheck/internal/game"
	"github.com/pithos-day/apcheck/internal/hoyolab"
)

// version を上げると、古い形式のキャッシュは読まずに捨てる。
const version = 1

// Cache はキャッシュファイルの中身。
type Cache struct {
	Version        int                     `json:"version"`
	AccountUID     string                  `json:"account_uid,omitempty"`
	Roles          []hoyolab.Role          `json:"roles,omitempty"`
	RolesFetchedAt time.Time               `json:"roles_fetched_at,omitzero"`
	Games          map[string]game.Stamina `json:"games,omitempty"`

	// 最後に取得を試みた時刻と、その結果。失敗したときに毎分 API を叩き直さないために使う。
	LastAttempt time.Time `json:"last_attempt,omitzero"`
	LastError   string    `json:"last_error,omitempty"`
	AuthError   bool      `json:"auth_error,omitempty"`

	// Notified は通知済みの記録。キーはゲームの Key。
	Notified map[string]Notified `json:"notified,omitempty"`
}

// Notified は 1 つのゲームについて、ある満タン予測時刻に対して送った通知。
type Notified struct {
	FullAt time.Time       `json:"full_at"`
	Sent   []time.Duration `json:"sent"` // 送った notify.before の値
}

// Load は path のキャッシュを読む。無い・壊れている・形式が古い場合は空のキャッシュを返す。
func Load(path string) Cache {
	empty := Cache{Version: version}
	b, err := os.ReadFile(path)
	if err != nil {
		return empty
	}
	var c Cache
	if err := json.Unmarshal(b, &c); err != nil || c.Version != version {
		return empty
	}
	return c
}

// Save は c を path に書く。UID などを含むので 0600 にする。
func Save(path string, c Cache) error {
	c.Version = version
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".cache-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(append(b, '\n')); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// Remove はキャッシュを消す。無ければ何もしない。
func Remove(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// Lock は path のロックを取る。ctx が終わるまでに取れなければエラーを返す。
// Waybar をマルチモニターで使うと同時に複数のプロセスが立つので、API を叩くのは 1 プロセスだけにする。
func Lock(ctx context.Context, path string) (unlock func(), err error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	l := flock.New(path)
	ok, err := l.TryLockContext(ctx, 100*time.Millisecond)
	if err != nil {
		return nil, fmt.Errorf("lock %s: %w", path, err)
	}
	if !ok {
		return nil, fmt.Errorf("lock %s: not acquired", path)
	}
	return func() { _ = l.Unlock() }, nil
}
