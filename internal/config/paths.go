package config

import (
	"os"
	"path/filepath"
)

// Paths は apcheck が読み書きするファイルの場所。
type Paths struct {
	Config     string // 設定ファイル
	CookieFile string // keyring が使えない場合の Cookie の保存先（0600）
	Cache      string // 取得結果のキャッシュ
	Lock       string // キャッシュ更新の排他に使うロックファイル
}

// ResolvePaths は XDG Base Directory に従ってパスを決める。configPath が空でなければ設定ファイルだけ差し替える。
func ResolvePaths(configPath string) (Paths, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return Paths{}, err
	}
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return Paths{}, err
	}
	p := Paths{
		Config:     filepath.Join(configDir, "apcheck", "config.toml"),
		CookieFile: filepath.Join(configDir, "apcheck", "cookie"),
		Cache:      filepath.Join(cacheDir, "apcheck", "cache.json"),
		Lock:       filepath.Join(cacheDir, "apcheck", "cache.lock"),
	}
	if configPath != "" {
		p.Config = configPath
	}
	return p, nil
}
