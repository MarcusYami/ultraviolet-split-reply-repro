#!/usr/bin/env bash
# Runs the repro on macOS or Linux. Writes results/<os>/{system.txt,none.txt,inproc.txt,heavy.txt} and the CSVs.
#
#   ./run.sh                 # N=200 runs per load line
#   N=500 ./run.sh
#
# Linux in a container (no host Go needed):
#   docker run --rm -v "$PWD":/w -w /w golang:1.27 ./run.sh
#
# Each load line holds every CPU for a short while, so run it on a machine you can spare.
set -euo pipefail
cd "$(dirname "$0")"

N=${N:-200}
os=$(go env GOOS)
out=results/$os
mkdir -p "$out" bin

{
  echo "date: $(date -u +%Y-%m-%dT%H:%M:%SZ)"
  echo "go: $(go version)"
  echo "uname: $(uname -srm)"
  echo "cpus: $(getconf _NPROCESSORS_ONLN 2>/dev/null || sysctl -n hw.logicalcpu)"
  echo "load average: $(uptime | sed 's/.*load averages*: //')"
  go list -m github.com/charmbracelet/ultraviolet
} > "$out/system.txt"

go build -o bin/load ./cmd/load

# none: no added load. inproc: 3 busy goroutines per CPU in the process. heavy: 10 per CPU.
for line in "none 0" "inproc 3" "heavy 10"; do
  set -- $line
  mkdir -p "$out/out-$1"
  ./bin/load -n "$N" -busy "$2" -csv "$out/out-$1/runs.csv" | tee "$out/$1.txt"
done

go test ./... 2>&1 | tee "$out/test.txt"
