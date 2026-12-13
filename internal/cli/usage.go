package cli

import "strings"

// isUsageError は cobra が返す引数まわりのエラーかどうかを、メッセージから判定する。
// cobra はこれらを型付きのエラーで返さないため、文言の先頭で見分けるしかない。
func isUsageError(err error) bool {
	msg := err.Error()
	for _, prefix := range []string{"unknown command", "accepts ", "requires at least", "requires at most", "unknown flag", "unknown shorthand flag"} {
		if strings.HasPrefix(msg, prefix) {
			return true
		}
	}
	return false
}
