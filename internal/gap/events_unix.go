//go:build !windows

package gap

import (
	"context"
	"fmt"
	"time"

	uv "github.com/charmbracelet/ultraviolet"
)

// Events runs ultraviolet's TerminalReader (with its default escape timeout) over a Reader and returns what it
// decoded, one line per event. On Windows the reader reads console input records, not an io.Reader, so this
// is not built there.
func Events(data string, at int, pause time.Duration) ([]string, error) {
	tr := uv.NewTerminalReader(&Reader{Data: data, At: at, Pause: pause}, "xterm-256color")
	evc := make(chan uv.Event, 64)
	errc := make(chan error, 1)
	go func() {
		errc <- tr.StreamEvents(context.Background(), evc)
		close(evc)
	}()
	var out []string
	for ev := range evc {
		out = append(out, fmt.Sprintf("%T %v", ev, ev))
	}
	return out, <-errc
}
