// apcheck は HoYoverse のゲームのスタミナを HoYoLAB から取得し、ターミナルや Waybar に表示する。
package main

import (
	"os"

	"github.com/pithos-day/apcheck/internal/cli"
)

func main() {
	os.Exit(cli.Execute(os.Args[1:], os.Stdout, os.Stderr))
}
