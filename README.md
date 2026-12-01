# ultraviolet: a console reply split across reads

A repro for a bug in [charmbracelet/ultraviolet](https://github.com/charmbracelet/ultraviolet): on Windows, a
terminal reply that the console host writes into a program's input can reach the `TerminalReader` in two
reads. If the second read comes more than `DefaultEscTimeout` (50 ms) after the first, the reader flushes the
unfinished sequence, and the rest of the reply is typed into the program as keys.

Public modules only (ultraviolet). Pinned: ultraviolet `6b8d4baf91b4`, Go 1.27.1 (the version of the failing
runs; `go.mod` says 1.26.0 as the floor, as `go mod tidy` sets it for this ultraviolet). Nothing here needs a console host, a ConPTY, or any load to show the
mechanism.

## The case

Bubble Tea v2 asks `ESC [ ? 2026 $ p` at startup (is synchronised output supported?). Under a ConPTY, conhost
answers itself, with `ESC [ ? 2026 ; 0 $ y`, straight into the program's console input. In VT input mode each
character of the answer is one `KEY_EVENT` record, and ultraviolet's Windows reader reads the records queued
at that moment. On a loaded machine the answer can be cut anywhere. If the rest is late by more than 50 ms:

- the head (`ESC [ ? 2 0`, or wherever the cut fell) becomes an `UnknownEvent`, an `esc` key or `alt+[`;
- the tail (`2 6 ; 0 $ y`) becomes six `KeyPressEvent`s, typed into whatever has focus.

On a Unix pty the same answer reaches one `read` as one string, so it is never cut.

## What is here

| Piece | What it does | Where it runs |
|---|---|---|
| `decoder_test.go` | The decoding side alone: the whole reply is one `ModeReportEvent`; cut at any of its 10 points, the tail decodes to one `KeyPressEvent` per character | every OS |
| `reader_unix_test.go` | The reader over an `io.Reader` that returns the reply in two reads: 10 ms apart gives one `ModeReportEvent`; 200 ms apart gives the head flushed and the tail as keys | macOS, Linux |
| `cmd/split` | The same, as a program: `-at` where to cut, `-pause` the gap. Deterministic: the gap is chosen, not waited for | macOS, Linux |
| `cmd/load` | The load run: the two halves written back to back into a pipe, busy goroutines on every CPU, counts of whole against split | macOS, Linux |
| `run.sh`, `run.ps1` | The scripts; `run.sh` writes `results/<os>/` | macOS, Linux (container: see the header); Windows |
| `.github/workflows/repro.yml` | One manual run on all three hosted runners | GitHub Actions |

On Windows ultraviolet's `streamData` reads console input records, not an `io.Reader`, so the reader-level
programs are not built there (`//go:build !windows`). What runs on Windows is the decoder test. The reader
itself, over a real ConPTY, is the CI record below.

    go run ./cmd/split -pause 200ms     # the tail is typed as keys
    go run ./cmd/split -pause 5ms       # one ModeReportEvent
    go test ./...

`TestLongPauseTypesTheTail` passes while the bug is present, and fails once the reader keeps a partial reply
(`ESC [ ?` begins no key).

## Results

From one run of `repro.yml` on GitHub's hosted runners, Go 1.27.1, ultraviolet `6b8d4baf91b4`:
[run 46747749522](https://github.com/MarcusYami/ultraviolet-split-reply-repro/actions/runs/46747749522). A
`cmd/load` cell reads "split of runs" (runs where the reply arrived cut and its tail was typed as keys). The
macOS job was first cancelled by GitHub before it started (no runner acquired); its cells are from the job's
rerun in the same run.

**`cmd/load`, 200 runs per line**

| Line | macOS (3 CPUs) | Linux (4 CPUs) | Windows |
|---|---|---|---|
| none (0 busy per CPU) | 0 of 200 | 0 of 200 | not built there |
| inproc (3 busy per CPU) | 0 of 200 | 0 of 200 | not built there |
| heavy (10 busy per CPU) | 1 of 200 | 0 of 200 | not built there |

**Decoder test and the two reader tests**

| | macOS | Linux | Windows |
|---|---|---|---|
| `go test ./...` | pass: 4 of 4 | pass: 4 of 4 | pass: 2 of 2 (the decoder tests; the reader tests are not built there) |

On Linux the two halves written back to back into a pipe never arrived 50 ms apart, even with 10 busy
goroutines per CPU, so `cmd/load` saw no split there. On macOS one run in 200 split at 10 busy goroutines per
CPU, and none at the lighter lines: a Unix pipe can cut the reply too, but only under heavy load and rarely.
The case above, a cut on most loaded runs, comes from the Windows console reader and a loaded console host. The decoder tests show the decoding
side on Linux and Windows, and the reader test shows the rest: `TestLongPauseTypesTheTail` on Linux decoded the reply cut 200 ms apart as
`UnknownEvent "\x1b[?20"` followed by six `KeyPressEvent`s, `2 6 ; 0 $ y`.

**The Windows reader over a real ConPTY: the CI record**

This row is not from this harness. It is from runs on record of a downstream test suite that starts a Bubble
Tea v2 program at a ConPTY on a `windows-latest` runner under `go test -race`, with several ConPTYs open at
once and 4 cores. At the commit before its workaround, both unfiltered runs on record failed with the tail of
the reply typed into a form's filter (`26;0$y`); with the workaround, 2 of 4 full runs were clean, and the
other two failed in ways not read as this one. That is a sample of 2 for the bug, taken as it came, not a
designed measurement.

## The mechanism, from the logs and the source

- A pty byte log on macOS shows the program writing `ESC[?2026$p ESC[?2027$p` and the terminal screen
  answering `ESC[?2026;0$y`, `ESC[?2027;0$y`. A pty byte log on `windows-latest` holds no `$p` read: the query
  never reaches the test's terminal, conhost takes it, and its answer goes into the program's input.
- `terminal_reader_windows.go` peeks the console input records queued at that moment and hands those to the
  parser. A read can end anywhere inside the reply.
- `terminal_reader.go`: `DefaultEscTimeout` is 50 ms; when it expires with an unfinished sequence in the
  buffer, `sendEvents(..., expired=true)` flushes it as keys.
- The reader that waits on the console handle (ultraviolet `f0c8309c9960`) wakes on the first record queued,
  which makes a read that ends inside a reply more likely.

## Possible directions

- Keep a partial CSI with a private marker (`ESC [ ?`) until its final byte arrives, rather than flushing at
  50 ms. No key starts with `ESC [ ?`.
- When the reader is waiting on queued records, read again before flushing once the timeout fires.

A program can work around it today with a `tea.WithFilter` that drops a DECRPM reply, or the tail of a split
one, in the first second of its life.
