package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

type waybarJSON struct {
	Text       string   `json:"text"`
	Tooltip    string   `json:"tooltip"`
	Class      []string `json:"class"`
	Percentage int      `json:"percentage"`
}

// runWaybar は waybar を実行し、終了コード 0 で 1 行の JSON を出したことを確かめる。
func runWaybar(t *testing.T, args ...string) waybarJSON {
	t.Helper()
	code, out, stderr := run(t, append([]string{"waybar"}, args...)...)
	if code != exitOK {
		t.Fatalf("code = %d, want 0 (stderr: %q)", code, stderr)
	}
	if strings.Count(out, "\n") != 1 || !strings.HasSuffix(out, "\n") {
		t.Fatalf("stdout is not one line: %q", out)
	}
	var v waybarJSON
	if err := json.Unmarshal([]byte(out), &v); err != nil {
		t.Fatalf("invalid JSON %q: %v", out, err)
	}
	return v
}

func hasClass(v waybarJSON, class string) bool {
	for _, c := range v.Class {
		if c == class {
			return true
		}
	}
	return false
}

// Waybar に表示を消されないよう、どんな状況でも exit 0 で JSON を出す。
func TestWaybarAlwaysOutputsJSON(t *testing.T) {
	t.Run("not logged in", func(t *testing.T) {
		isolate(t)
		newFakeHoyolab(t)
		v := runWaybar(t)
		if !hasClass(v, "auth-error") || !strings.Contains(v.Tooltip, "apcheck login") {
			t.Errorf("got %+v", v)
		}
	})
	t.Run("broken config", func(t *testing.T) {
		configHome, _ := isolate(t)
		path := filepath.Join(configHome, "apcheck", "config.toml")
		os.MkdirAll(filepath.Dir(path), 0o755)
		os.WriteFile(path, []byte("refresh_interval = \n"), 0o644)
		if v := runWaybar(t); !hasClass(v, "error") {
			t.Errorf("got %+v", v)
		}
	})
	t.Run("unknown flag", func(t *testing.T) {
		isolate(t)
		if v := runWaybar(t, "--nosuch"); !hasClass(v, "error") || !strings.Contains(v.Tooltip, "nosuch") {
			t.Errorf("got %+v", v)
		}
	})
	t.Run("unknown game", func(t *testing.T) {
		isolate(t)
		if v := runWaybar(t, "--game", "hi3"); !hasClass(v, "error") {
			t.Errorf("got %+v", v)
		}
	})
	t.Run("api down", func(t *testing.T) {
		isolate(t)
		t.Setenv(envBBSBase, "http://127.0.0.1:1")
		t.Setenv(envZZZBase, "http://127.0.0.1:1")
		t.Setenv("APCHECK_COOKIE", fakeCookie)
		if v := runWaybar(t); !hasClass(v, "error") || v.Text != "AP --" {
			t.Errorf("got %+v", v)
		}
	})
}

func TestWaybarShowsStamina(t *testing.T) {
	isolate(t)
	f := newFakeHoyolab(t)
	login(t)

	v := runWaybar(t, "--game", "hsr,zzz")
	if v.Text != "󰔛 250 󰂄 240" {
		t.Errorf("Text = %q", v.Text)
	}
	if !hasClass(v, "full") || v.Percentage != 100 {
		t.Errorf("Class = %v, Percentage = %d", v.Class, v.Percentage)
	}

	// 2 回目はキャッシュから計算し、API を叩かない。
	calls := f.calls.Load()
	runWaybar(t, "--game", "hsr,zzz")
	if got := f.calls.Load(); got != calls {
		t.Errorf("API was called %d times on the second run", got-calls)
	}

	// API が落ちたら、キャッシュの値に stale を付けて表示する。
	f.retcode.Store(10101)
	run(t, "refresh", "--game", "hsr,zzz")
	v = runWaybar(t, "--game", "hsr,zzz")
	if v.Text != "󰔛 250 󰂄 240" || !hasClass(v, "stale") {
		t.Errorf("after failure: %+v", v)
	}
}

// マルチモニターでは Waybar のバーごとに同時にプロセスが立つ。API を叩くのは 1 回だけにする。
func TestWaybarConcurrentRunsFetchOnce(t *testing.T) {
	isolate(t)
	f := newFakeHoyolab(t)
	t.Setenv("APCHECK_COOKIE", fakeCookie)

	var wg sync.WaitGroup
	for range 5 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			runWaybar(t, "--game", "hsr")
		}()
	}
	wg.Wait()
	// getUserFullInfo, getGameRecordCard, note の 3 回。
	if got := f.calls.Load(); got != 3 {
		t.Errorf("API calls = %d, want 3", got)
	}
}

func TestStatus(t *testing.T) {
	isolate(t)
	f := newFakeHoyolab(t)

	if code, _, _ := run(t, "status"); code != exitAuth {
		t.Errorf("not logged in: code = %d, want %d", code, exitAuth)
	}

	login(t)
	code, out, stderr := run(t, "status", "--game", "hsr")
	if code != exitOK || !strings.Contains(out, "hsr   250/300  05h00m") {
		t.Errorf("code = %d, stdout = %q, stderr = %q", code, out, stderr)
	}

	// refresh で値が変わる。
	f.hsrValue.Store(260)
	code, out, _ = run(t, "refresh", "--game", "hsr")
	if code != exitOK || !strings.Contains(out, "260/300") {
		t.Errorf("refresh: code = %d, stdout = %q", code, out)
	}

	// 取得に失敗しても、キャッシュがあれば警告だけで exit 0。
	f.retcode.Store(10101)
	code, out, stderr = run(t, "status", "--game", "hsr", "--refresh")
	if code != exitOK || !strings.Contains(out, "260/300") || !strings.Contains(stderr, "warning") {
		t.Errorf("stale: code = %d, stdout = %q, stderr = %q", code, out, stderr)
	}

	// Cookie の期限切れは exit 3 にする。
	f.retcode.Store(-100)
	if code, _, _ = run(t, "refresh", "--game", "hsr"); code != exitAuth {
		t.Errorf("expired: code = %d, want %d", code, exitAuth)
	}
}

func TestStatusJSON(t *testing.T) {
	isolate(t)
	newFakeHoyolab(t)
	login(t)
	code, out, _ := run(t, "status", "--json", "--game", "hsr")
	if code != exitOK {
		t.Fatalf("code = %d", code)
	}
	var v struct {
		Games []struct {
			Key     string `json:"key"`
			Current int    `json:"current"`
		} `json:"games"`
	}
	if err := json.Unmarshal([]byte(out), &v); err != nil {
		t.Fatal(err)
	}
	if len(v.Games) != 1 || v.Games[0].Key != "hsr" || v.Games[0].Current != 250 {
		t.Errorf("got %+v", v)
	}
}

func TestRefreshSignalRange(t *testing.T) {
	isolate(t)
	if code, _, _ := run(t, "refresh", "--signal", "99"); code != exitUsage {
		t.Errorf("code = %d, want %d", code, exitUsage)
	}
}

func TestWaybarTemplateFlags(t *testing.T) {
	isolate(t)
	newFakeHoyolab(t)
	t.Setenv("APCHECK_COOKIE", fakeCookie)

	v := runWaybar(t, "--game", "hsr,zzz", "--text", "{{range .Games}}{{.Key}}={{.Current}} {{end}}", "--tooltip", "")
	if v.Text != "hsr=250 zzz=240" {
		t.Errorf("Text = %q", v.Text)
	}
	// 空文字を渡しても、設定ファイルの値に戻らず空になる。
	if v.Tooltip != "" {
		t.Errorf("Tooltip = %q, want empty", v.Tooltip)
	}
}
