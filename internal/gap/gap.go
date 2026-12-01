// Package gap feeds a terminal reader a byte string in two reads with a chosen pause between them.
//
// Ultraviolet's Windows reader hands the parser whatever console input records are queued when it looks. In
// VT input mode a reply such as the DECRPM answer to a mode query is one KEY_EVENT record per character, so a
// read can end anywhere inside it. Reader reproduces that: Read returns Data[:At], waits Pause, then returns
// Data[At:], then io.EOF. Nothing here depends on timing luck.
package gap

import (
	"io"
	"time"
)

// Reply is the answer a console host gives to the query ESC [ ? 2026 $ p when it does not know mode 2026.
const Reply = "\x1b[?2026;0$y"

// Reader returns Data in two reads, Pause apart, split before byte At.
type Reader struct {
	Data  string
	At    int
	Pause time.Duration
	n     int
}

// Read implements io.Reader.
func (r *Reader) Read(p []byte) (int, error) {
	switch r.n {
	case 0:
		r.n++
		return copy(p, r.Data[:r.At]), nil
	case 1:
		r.n++
		time.Sleep(r.Pause)
		return copy(p, r.Data[r.At:]), nil
	}
	return 0, io.EOF
}
