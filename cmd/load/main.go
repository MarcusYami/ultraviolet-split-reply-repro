//go:build !windows

// Command load is the load run: the same split, but the pause is not chosen. A writer goroutine writes the
// reply's two halves back to back into a pipe, and the reader under test gets them as the scheduler allows,
// while busy goroutines hold the CPUs. The count is how many runs the reply arrived whole and how many split
// with the tail typed as keys. It prints a summary to stdout and, with -csv, one row per run.
//
//	go run ./cmd/load -n 200 -busy 3 -csv out/runs.csv
//
// -busy is busy goroutines per CPU (0 for no load). The hit rate depends on the machine, so each result
// table row names the system it came from.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"sync/atomic"
	"time"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/example/uv-split-repro/internal/gap"
)

func main() {
	n := flag.Int("n", 200, "runs")
	busy := flag.Int("busy", 3, "busy goroutines per CPU")
	csvPath := flag.String("csv", "", "write one row per run here")
	flag.Parse()

	var stop atomic.Bool
	for i := 0; i < *busy*runtime.NumCPU(); i++ {
		go func() {
			x := 1
			for !stop.Load() {
				x = x*31 + 7
			}
			_ = x
		}()
	}

	var rows strings.Builder
	rows.WriteString("run,result,events\n")
	whole, split := 0, 0
	for i := 1; i <= *n; i++ {
		evs := run(i%(len(gap.Reply)-1) + 1)
		res := "split"
		if len(evs) == 1 && strings.HasPrefix(evs[0], "uv.ModeReportEvent") {
			res = "whole"
			whole++
		} else {
			split++
		}
		fmt.Fprintf(&rows, "%d,%s,%q\n", i, res, strings.Join(evs, " | "))
	}
	stop.Store(true)
	fmt.Printf("%s/%s go %s cpus %d busy/cpu %d: %d runs, reply whole %d, split %d (%.1f%%)\n",
		runtime.GOOS, runtime.GOARCH, runtime.Version(), runtime.NumCPU(), *busy, *n, whole, split,
		100*float64(split)/float64(*n))
	if *csvPath != "" {
		if err := os.WriteFile(*csvPath, []byte(rows.String()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}

// run writes the reply in two writes, split before byte at, and returns the decoded events.
func run(at int) []string {
	pr, pw := io.Pipe()
	tr := uv.NewTerminalReader(pr, "xterm-256color")
	evc := make(chan uv.Event, 64)
	done := make(chan struct{})
	go func() {
		_ = tr.StreamEvents(context.Background(), evc)
		close(done)
	}()
	go func() {
		_, _ = pw.Write([]byte(gap.Reply[:at]))
		_, _ = pw.Write([]byte(gap.Reply[at:]))
		// Leave the reader time to settle, so a head waiting on its timeout is flushed before EOF.
		time.Sleep(3 * uv.DefaultEscTimeout)
		pw.Close()
	}()
	var out []string
	for {
		select {
		case ev := <-evc:
			out = append(out, fmt.Sprintf("%T %v", ev, ev))
		case <-done:
			for {
				select {
				case ev := <-evc:
					out = append(out, fmt.Sprintf("%T %v", ev, ev))
				default:
					return out
				}
			}
		}
	}
}
