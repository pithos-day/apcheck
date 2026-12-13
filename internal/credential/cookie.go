// Package credential は HoYoLAB の Cookie の整形と保存を扱う。
package credential

import (
	"errors"
	"strings"
)

// keptKeys は保存する Cookie のキー。ブラウザの Cookie には追跡用の値も混ざるため、認証に要るものだけ残す。
// アカウントによって v1（ltoken / ltuid）だけ、v2 だけ、両方のいずれもあり得る。
var keptKeys = []string{"ltoken", "ltuid", "ltoken_v2", "ltuid_v2", "ltmid_v2"}

// ErrNoToken は Cookie に認証用のキーが無いことを表す。
var ErrNoToken = errors.New("cookie has neither ltoken/ltuid nor ltoken_v2/ltuid_v2")

// Normalize はブラウザからコピーした Cookie 文字列から認証用のキーだけを抜き出し、決まった順に並べる。
func Normalize(raw string) (string, error) {
	values := map[string]string{}
	for _, part := range strings.Split(raw, ";") {
		k, v, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok || v == "" {
			continue
		}
		values[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}

	v1 := values["ltoken"] != "" && values["ltuid"] != ""
	v2 := values["ltoken_v2"] != "" && (values["ltuid_v2"] != "" || values["ltmid_v2"] != "")
	if !v1 && !v2 {
		return "", ErrNoToken
	}

	var parts []string
	for _, k := range keptKeys {
		if v, ok := values[k]; ok {
			parts = append(parts, k+"="+v)
		}
	}
	return strings.Join(parts, "; "), nil
}
