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
