package repro

import (
	"testing"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/example/uv-split-repro/internal/gap"
)

// The decoding side alone, on every OS: the whole reply is one DECRPM event, and any prefix of it that ends
// inside it is not. The tail after a split is typed as keys.
func TestWholeReplyIsOneModeReport(t *testing.T) {
	var d uv.EventDecoder
	n, ev := d.Decode([]byte(gap.Reply))
	if n != len(gap.Reply) {
		t.Fatalf("consumed %d of %d bytes", n, len(gap.Reply))
	}
	if _, ok := ev.(uv.ModeReportEvent); !ok {
		t.Fatalf("whole reply decoded as %T %v, want ModeReportEvent", ev, ev)
	}
}

func TestSplitReplyTailIsTypedAsKeys(t *testing.T) {
	for at := 1; at < len(gap.Reply); at++ {
		head, tail := gap.Reply[:at], gap.Reply[at:]

		var hd uv.EventDecoder
		if _, ev := hd.Decode([]byte(head)); isReport(ev) {
			t.Errorf("split at %d: head %q decoded as a report", at, head)
		}

		// The tail holds no ESC, so each of its characters is a key.
		var td uv.EventDecoder
		keys := 0
		for rest := []byte(tail); len(rest) > 0; {
			n, ev := td.Decode(rest)
			if n <= 0 {
				t.Fatalf("split at %d: no progress on %q", at, rest)
			}
			if _, ok := ev.(uv.KeyPressEvent); ok {
				keys++
			}
			rest = rest[n:]
		}
		if keys != len(tail) {
			t.Errorf("split at %d: tail %q gave %d key events, want %d", at, tail, keys, len(tail))
		}
	}
}

func isReport(ev uv.Event) bool { _, ok := ev.(uv.ModeReportEvent); return ok }
