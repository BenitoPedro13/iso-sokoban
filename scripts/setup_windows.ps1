Param()
Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

Write-Host "[setup] Checking prerequisites..."

function HasCmd($cmd) {
  $null -ne (Get-Command $cmd -ErrorAction SilentlyContinue)
}

if (-not (HasCmd "go")) {
  Write-Warning "Go is not installed. Install Go 1.22+: https://go.dev/dl/"
}

if (HasCmd "choco") {
  choco install -y raylib || Write-Warning "Failed to install raylib via choco. Consider building from source: https://github.com/raysan5/raylib"
} else {
  Write-Warning "Chocolatey not found. Install from https://chocolatey.org/ or build raylib from source."
}

Write-Host "[setup] Fetching Go dependencies..."
try { go get github.com/gen2brain/raylib-go/raylib } catch {}
try { go mod tidy } catch {}

Write-Host "[setup] Done. Try: make build; make run"

