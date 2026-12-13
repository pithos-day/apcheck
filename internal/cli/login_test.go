package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func runWithStdin(t *testing.T, stdin string, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errOut bytes.Buffer
	root := newRootCommand(&out, &errOut)
	root.SetIn(strings.NewReader(stdin))
	code = executeCommand(root, args, &errOut)
	return code, out.String(), errOut.String()
}

// login は Cookie を file に保存する。
func login(t *testing.T) {
	t.Helper()
	code, _, stderr := runWithStdin(t, "_MHYUUID=x; "+fakeCookie+"; mi18nLang=ja-jp\n", "login", "--stdin", "--store", "file")
	if code != exitOK {
		t.Fatalf("login: code = %d, stderr = %q", code, stderr)
	}
}

func TestLoginSavesNormalizedCookie(t *testing.T) {
	configHome, _ := isolate(t)
	newFakeHoyolab(t)

	code, out, stderr := runWithStdin(t, "_MHYUUID=x; "+fakeCookie+"\n", "login", "--stdin", "--store", "file")
	if code != exitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(out, "uid 42") {
		t.Errorf("stdout = %q, want it to contain uid", out)
	}
	b, err := os.ReadFile(filepath.Join(configHome, "apcheck", "cookie"))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(string(b)); got != fakeCookie {
		t.Errorf("saved cookie = %q, want %q", got, fakeCookie)
	}
}

func TestLoginRejects(t *testing.T) {
	isolate(t)
	newFakeHoyolab(t)
	tests := map[string]struct {
		stdin string
		want  int
	}{
		"no token":       {"mi18nLang=ja-jp\n", exitUsage},
		"empty":          {"", exitUsage},
		"invalid cookie": {"ltoken=wrong; ltuid=1\n", exitAuth},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if code, _, _ := runWithStdin(t, tt.stdin, "login", "--stdin", "--store", "file"); code != tt.want {
				t.Errorf("code = %d, want %d", code, tt.want)
			}
		})
	}
}

func TestAccounts(t *testing.T) {
	isolate(t)
	newFakeHoyolab(t)
	login(t)

	code, out, stderr := run(t, "accounts")
	if code != exitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	for _, want := range []string{"hsr   800000001", "zzz   1300000001", "-     1 "} {
		if !strings.Contains(out, want) {
			t.Errorf("stdout does not contain %q:\n%s", want, out)
		}
	}
}

func TestAccountsInvalidCookie(t *testing.T) {
	isolate(t)
	newFakeHoyolab(t)
	t.Setenv("APCHECK_COOKIE", "ltoken=wrong; ltuid=1")
	if code, _, _ := run(t, "accounts"); code != exitAuth {
		t.Errorf("code = %d, want %d", code, exitAuth)
	}
}

func TestLoginKeyringRemovesFile(t *testing.T) {
	configHome, _ := isolate(t)
	newFakeHoyolab(t)
	login(t) // まず file に保存する

	code, out, stderr := runWithStdin(t, fakeCookie+"\n", "login", "--stdin")
	if code != exitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(out, "saved to keyring") {
		t.Errorf("stdout = %q", out)
	}
	// file に古い Cookie が残ると keyring より先に読まれる。
	if _, err := os.Stat(filepath.Join(configHome, "apcheck", "cookie")); !os.IsNotExist(err) {
		t.Errorf("cookie file still exists: %v", err)
	}
	if code, _, stderr := run(t, "accounts"); code != exitOK {
		t.Errorf("accounts after keyring login: code = %d, stderr = %q", code, stderr)
	}

	if code, _, _ := run(t, "logout"); code != exitOK {
		t.Fatalf("logout: code = %d", code)
	}
	if code, _, _ := run(t, "accounts"); code != exitAuth {
		t.Errorf("accounts after logout: code = %d, want %d", code, exitAuth)
	}
}

func TestNotLoggedInExitsWithAuth(t *testing.T) {
	for _, args := range [][]string{{"accounts"}, {"status"}, {"refresh"}, {"notify"}} {
		t.Run(args[0], func(t *testing.T) {
			isolate(t)
			code, _, stderr := run(t, args...)
			if code != exitAuth {
				t.Errorf("code = %d, want %d", code, exitAuth)
			}
			if !strings.Contains(stderr, "not logged in") {
				t.Errorf("stderr = %q, want it to mention not logged in", stderr)
			}
		})
	}
}
