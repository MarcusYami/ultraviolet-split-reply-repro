//go:build !windows

package repro

import (
	"strings"
	"testing"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/example/uv-split-repro/internal/gap"
)

const at = len("\x1b[?20") // the split the draft names: head "\x1b[?20", tail "26;0$y"

// Pause under the escape timeout: the reader waits for the rest, and the reply is one event.
func TestShortPauseKeepsTheReplyWhole(t *testing.T) {
	evs, err := gap.Events(gap.Reply, at, uv.DefaultEscTimeout/5)
	if err != nil {
		t.Fatal(err)
	}
	if len(evs) != 1 || !strings.HasPrefix(evs[0], "uv.ModeReportEvent") {
		t.Fatalf("got %q, want one ModeReportEvent", evs)
	}
}

// Pause over the escape timeout: the reader flushes the head, and the tail comes through as typed keys.
// This test passes while the bug is present; it fails once ultraviolet keeps the partial reply.
func TestLongPauseTypesTheTail(t *testing.T) {
	evs, err := gap.Events(gap.Reply, at, 4*uv.DefaultEscTimeout)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("events: %q", evs)
	keys := 0
	for _, e := range evs {
		if strings.HasPrefix(e, "uv.KeyPressEvent") {
			keys++
		}
	}
	if keys == 0 {
		t.Fatalf("no key events from the tail: %q", evs)
	}
}
