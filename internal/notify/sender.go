package notify

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// Sender は通知を送る。
type Sender interface {
	Send(ctx context.Context, m Message) error
}

// NotifySend は notify-send で通知を送る。
type NotifySend struct{}

func (NotifySend) Send(ctx context.Context, m Message) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "notify-send",
		"--app-name=apcheck",
		// dunst などは同じ値の通知を置き換える。「あと 30 分」の通知を「満タン」で置き換えるため。
		"--hint=string:x-canonical-private-synchronous:apcheck-"+m.Key,
		m.Title, m.Body)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("notify-send: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}
