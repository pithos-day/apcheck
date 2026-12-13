package cli

import (
	"bytes"
	"debug/elf"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// SIGRTMIN は libc が予約する分だけずれる。カーネルの値は 32 だが、glibc は 34、musl は 35 を SIGRTMIN とする。
// Waybar は自分のリンクした libc の SIGRTMIN を基準にするので、Waybar のバイナリから判断する。
const (
	sigrtminGlibc = 34
	sigrtminMusl  = 35
	sigrtmax      = 64
)

// maxWaybarSignal は musl でも SIGRTMAX を超えない N の上限。
const maxWaybarSignal = sigrtmax - sigrtminMusl

// signalWaybar は自分のユーザーで動いている全ての waybar に SIGRTMIN+n を送る（pkill -RTMIN+n waybar 相当）。
func signalWaybar(n int) error {
	pids, err := waybarPIDs()
	if err != nil {
		return err
	}
	if len(pids) == 0 {
		return errors.New("no waybar process found")
	}
	var errs []error
	for _, pid := range pids {
		sig := syscall.Signal(sigrtmin(pid) + n)
		if err := syscall.Kill(pid, sig); err != nil {
			errs = append(errs, fmt.Errorf("pid %d: %w", pid, err))
		}
	}
	return errors.Join(errs...)
}

func waybarPIDs() ([]int, error) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, err
	}
	uid := os.Getuid()
	var pids []int
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		comm, err := os.ReadFile(filepath.Join("/proc", e.Name(), "comm"))
		if err != nil || strings.TrimSpace(string(comm)) != "waybar" {
			continue
		}
		info, err := os.Stat(filepath.Join("/proc", e.Name()))
		if err != nil {
			continue
		}
		if st, ok := info.Sys().(*syscall.Stat_t); ok && int(st.Uid) == uid {
			pids = append(pids, pid)
		}
	}
	return pids, nil
}

// sigrtmin は pid のプロセスの動的リンカから libc を見分け、その SIGRTMIN を返す。
func sigrtmin(pid int) int {
	f, err := elf.Open(filepath.Join("/proc", strconv.Itoa(pid), "exe"))
	if err != nil {
		return sigrtminGlibc
	}
	defer f.Close()
	for _, p := range f.Progs {
		if p.Type != elf.PT_INTERP {
			continue
		}
		b := make([]byte, p.Filesz)
		if _, err := p.ReadAt(b, 0); err == nil && bytes.Contains(b, []byte("musl")) {
			return sigrtminMusl
		}
	}
	return sigrtminGlibc
}
