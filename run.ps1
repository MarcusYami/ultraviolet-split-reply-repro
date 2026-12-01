# Windows. Runs the decoder test (the reader's own Windows code reads console records, not an io.Reader, so
# the reader-level programs are not built here). Writes results\windows\system.txt and test.txt.
#
#   powershell -File run.ps1
#
# The reader itself, over a real ConPTY, is the CI record described in README.md, not something this script
# reproduces.
$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
$out = 'results\windows'
New-Item -ItemType Directory -Force $out | Out-Null

@(
  "date: $((Get-Date).ToUniversalTime().ToString('yyyy-MM-ddTHH:mm:ssZ'))"
  "go: $(go version)"
  "os: $([System.Environment]::OSVersion.VersionString)"
  "cpus: $env:NUMBER_OF_PROCESSORS"
  (go list -m github.com/charmbracelet/ultraviolet)
) | Set-Content "$out\system.txt"

go test -v ./... 2>&1 | Tee-Object "$out\test.txt"
