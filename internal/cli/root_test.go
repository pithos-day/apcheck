package cli

import (
	"bytes"
	"strings"
	"testing"
)

func run(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code = Execute(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestVersion(t *testing.T) {
	code, out, _ := run(t, "version")
	if code != exitOK {
		t.Fatalf("code = %d, want %d", code, exitOK)
	}
	if !strings.HasPrefix(out, "apcheck ") {
		t.Errorf("stdout = %q, want prefix %q", out, "apcheck ")
	}
}

func TestUsageErrors(t *testing.T) {
	tests := map[string][]string{
		"unknown command": {"nosuch"},
		"unknown flag":    {"version", "--nosuch"},
		"extra argument":  {"version", "extra"},
	}
	for name, args := range tests {
		t.Run(name, func(t *testing.T) {
			if code, _, _ := run(t, args...); code != exitUsage {
				t.Errorf("code = %d, want %d", code, exitUsage)
			}
		})
	}
}

// isolate は XDG のディレクトリを一時ディレクトリに向け、実際の設定やキャッシュに触れないようにする。
func isolate(t *testing.T) (configHome, cacheHome string) {
	t.Helper()
	configHome, cacheHome = t.TempDir(), t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configHome)
	t.Setenv("XDG_CACHE_HOME", cacheHome)
	return configHome, cacheHome
}

func TestConfigInit(t *testing.T) {
	configHome, _ := isolate(t)
	want := configHome + "/apcheck/config.toml"

	code, out, _ := run(t, "config", "init")
	if code != exitOK || strings.TrimSpace(out) != want {
		t.Fatalf("code = %d, stdout = %q, want %q", code, out, want)
	}
	if code, _, _ := run(t, "config", "init"); code != exitError {
		t.Errorf("second init: code = %d, want %d", code, exitError)
	}
	if code, _, _ := run(t, "config", "init", "--force"); code != exitOK {
		t.Errorf("init --force: code = %d, want %d", code, exitOK)
	}
}

func TestConfigPath(t *testing.T) {
	isolate(t)
	code, out, _ := run(t, "config", "path", "--config", "/tmp/x.toml")
	if code != exitOK || !strings.Contains(out, "config  /tmp/x.toml\n") {
		t.Errorf("code = %d, stdout = %q", code, out)
	}
}
