// Package config は設定ファイルの読み込みと既定値を扱う。
package config

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"

	"github.com/pithos-day/apcheck/internal/game"
)

// Template は `config init` で書き出す設定ファイル。既定値もここから読む。
//
//go:embed default.toml
var Template []byte

// Duration は "30m" のような文字列で書ける time.Duration。
type Duration time.Duration

func (d *Duration) UnmarshalText(b []byte) error {
	v, err := time.ParseDuration(string(b))
	if err != nil {
		return err
	}
	*d = Duration(v)
	return nil
}

func (d Duration) MarshalText() ([]byte, error) { return []byte(time.Duration(d).String()), nil }

// Std は time.Duration に戻す。
func (d Duration) Std() time.Duration { return time.Duration(d) }

type Config struct {
	RefreshInterval Duration        `toml:"refresh_interval"`
	NearFullRatio   float64         `toml:"near_full_ratio"`
	Waybar          Waybar          `toml:"waybar"`
	Notify          Notify          `toml:"notify"`
	Games           map[string]Game `toml:"games"`
}

type Waybar struct {
	Text    string `toml:"text"`
	Tooltip string `toml:"tooltip"`
}

type Notify struct {
	Enabled bool       `toml:"enabled"`
	Before  []Duration `toml:"before"`
	Grace   Duration   `toml:"grace"`
}

type Game struct {
	Enabled *bool  `toml:"enabled"`
	Icon    string `toml:"icon"`
	UID     string `toml:"uid"`
}

// minRefreshInterval は HoYoLAB のレートリミットに当たらないための下限。
const minRefreshInterval = time.Minute

// Default は埋め込んだ設定ファイルから既定値を作る。
func Default() Config {
	var c Config
	if err := toml.Unmarshal(Template, &c); err != nil {
		panic(fmt.Sprintf("config: embedded default.toml is invalid: %v", err))
	}
	return c
}

// Load は path の設定を既定値に重ねて読む。ファイルが無ければ既定値を返す。
func Load(path string) (Config, error) {
	c := Default()
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return Config{}, err
	}

	defaults := c.Games
	c.Games = nil
	dec := toml.NewDecoder(bytes.NewReader(b)).DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}
	c.Games = mergeGames(defaults, c.Games)
	if err := c.validate(); err != nil {
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}
	return c, nil
}

// mergeGames はゲームごとに、書かれていない項目を既定値で埋める。
// go-toml はマップの値を丸ごと置き換えるため、項目単位の重ね合わせは自分で行う。
func mergeGames(defaults, user map[string]Game) map[string]Game {
	merged := make(map[string]Game, len(defaults))
	for k, v := range defaults {
		merged[k] = v
	}
	for k, u := range user {
		d := merged[k]
		if u.Enabled != nil {
			d.Enabled = u.Enabled
		}
		if u.Icon != "" {
			d.Icon = u.Icon
		}
		if u.UID != "" {
			d.UID = u.UID
		}
		merged[k] = d
	}
	return merged
}

func (c Config) validate() error {
	if c.RefreshInterval.Std() < minRefreshInterval {
		return fmt.Errorf("refresh_interval must be at least %s", minRefreshInterval)
	}
	if c.NearFullRatio <= 0 || c.NearFullRatio > 1 {
		return fmt.Errorf("near_full_ratio must be in (0, 1], got %v", c.NearFullRatio)
	}
	for k := range c.Games {
		if _, ok := game.ByKey(k); !ok {
			return fmt.Errorf("games.%s: unknown game (want %s)", k, knownGames())
		}
	}
	for _, b := range c.Notify.Before {
		if b < 0 {
			return fmt.Errorf("notify.before must not be negative, got %s", b.Std())
		}
	}
	return nil
}

// knownGames は対応しているゲームの Key を "gi, hsr or zzz" の形で返す。エラーメッセージに使う。
func knownGames() string {
	var keys []string
	for _, s := range game.All() {
		keys = append(keys, s.Key)
	}
	last := len(keys) - 1
	return strings.Join(keys[:last], ", ") + " or " + keys[last]
}

// BeforeDurations は notify.before を time.Duration に直す。
func (n Notify) BeforeDurations() []time.Duration {
	ds := make([]time.Duration, len(n.Before))
	for i, b := range n.Before {
		ds[i] = b.Std()
	}
	return ds
}

// Enabled は有効なゲームを決まった順で返す。only が空でなければ、その中から選ぶ（--game）。
func (c Config) Enabled(only []string) ([]game.Spec, error) {
	if len(only) > 0 {
		var specs []game.Spec
		for _, k := range only {
			s, ok := game.ByKey(k)
			if !ok {
				return nil, fmt.Errorf("unknown game %q (want %s)", k, knownGames())
			}
			specs = append(specs, s)
		}
		return specs, nil
	}
	var specs []game.Spec
	for _, s := range game.All() {
		if g, ok := c.Games[s.Key]; ok && g.Enabled != nil && *g.Enabled {
			specs = append(specs, s)
		}
	}
	return specs, nil
}
