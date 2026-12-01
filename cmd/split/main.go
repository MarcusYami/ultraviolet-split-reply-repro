//go:build !windows

// Command split feeds ultraviolet's terminal reader the DECRPM reply in two reads and prints what it decodes.
//
//	go run ./cmd/split -pause 200ms     # over the 50 ms escape timeout: the tail is typed as keys
//	go run ./cmd/split -pause 5ms       # under it: one ModeReportEvent
//	go run ./cmd/split -at 1 -pause 1s  # split anywhere in the reply (1 to 10)
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/example/uv-split-repro/internal/gap"
)

func main() {
	at := flag.Int("at", len("\x1b[?20"), "byte of the reply to split before (1 to len-1)")
	pause := flag.Duration("pause", 200*time.Millisecond, "pause between the two reads")
	flag.Parse()
	if *at < 1 || *at >= len(gap.Reply) {
		fmt.Fprintf(os.Stderr, "-at must be 1 to %d\n", len(gap.Reply)-1)
		os.Exit(2)
	}
	fmt.Printf("reply %q split %q + %q, pause %v\n", gap.Reply, gap.Reply[:*at], gap.Reply[*at:], *pause)
	evs, err := gap.Events(gap.Reply, *at, *pause)
	for _, e := range evs {
		fmt.Println(" ", e)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
