package cli

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/pithos-day/apcheck/internal/notify"
)

type fakeSender struct {
	mu   sync.Mutex
	sent []notify.Message
}

func (f *fakeSender) Send(_ context.Context, m notify.Message) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, m)
	return nil
}

func (f *fakeSender) keys() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var ks []string
	for _, m := range f.sent {
		ks = append(ks, m.Key)
	}
	return ks
}

func useFakeSender(t *testing.T) *fakeSender {
	t.Helper()
	f := &fakeSender{}
	orig := newSender
	newSender = func() notify.Sender { return f }
	t.Cleanup(func() { newSender = orig })
	return f
}

func enableNotify(t *testing.T, configHome string) {
	t.Helper()
	path := filepath.Join(configHome, "apcheck", "config.toml")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("[notify]\nenabled = true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestWaybarNotifiesOnce(t *testing.T) {
	configHome, _ := isolate(t)
	newFakeHoyolab(t) // HSR は 250/300、ZZZ は満タン
	t.Setenv("APCHECK_COOKIE", fakeCookie)
	sender := useFakeSender(t)
	enableNotify(t, configHome)

	// マルチモニターで同時に動いても、通知は 1 回だけ。
	var wg sync.WaitGroup
	for range 3 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			runWaybar(t, "--game", "hsr,zzz")
		}()
	}
	wg.Wait()
	runWaybar(t, "--game", "hsr,zzz")

	if got := sender.keys(); len(got) != 1 || got[0] != "zzz" {
		t.Errorf("sent = %v, want [zzz]", got)
	}
}

func TestWaybarDoesNotNotifyWhenDisabled(t *testing.T) {
	isolate(t)
	newFakeHoyolab(t)
	t.Setenv("APCHECK_COOKIE", fakeCookie)
	sender := useFakeSender(t)

	runWaybar(t, "--game", "zzz")
	if got := sender.keys(); len(got) != 0 {
		t.Errorf("sent = %v, want none (notify.enabled is false by default)", got)
	}

	// notify サブコマンドは notify.enabled に関係なく通知する。
	if code, _, stderr := run(t, "notify", "--game", "zzz"); code != exitOK {
		t.Fatalf("notify: code = %d, stderr = %q", code, stderr)
	}
	if got := sender.keys(); len(got) != 1 {
		t.Errorf("sent = %v, want one", got)
	}
}

func TestNotifyTest(t *testing.T) {
	isolate(t)
	sender := useFakeSender(t)
	if code, _, _ := run(t, "notify", "--test"); code != exitOK {
		t.Fatalf("code = %d", code)
	}
	if got := sender.keys(); len(got) != 1 || got[0] != "test" {
		t.Errorf("sent = %v", got)
	}
}
