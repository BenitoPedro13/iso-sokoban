# Iso Sokoban (Go + raylib-go)

Minimal, runnable 2D isometric Sokoban-like game using Go 1.22 and raylib-go. Includes a tiny sample level, simple scenes (title, game, pause, win), pixel-perfect scaling via render texture (nearest filter), deterministic update, and stubbed SFX with mute toggle.

Quickstart
- macOS: `brew install raylib` then `make run`
- Ubuntu/Debian: `sudo apt-get update && sudo apt-get install -y libraylib-dev pkg-config build-essential` then `make run`
- Fedora: `sudo dnf install -y raylib-devel pkg-config @development-tools` then `make run`
- Arch: `sudo pacman -S --noconfirm raylib base-devel pkgconf` then `make run`
- Windows (PowerShell + Chocolatey): `choco install -y raylib` then `make run`

If system packages aren’t available, build raylib from source: https://github.com/raysan5/raylib

Controls
- Move: WASD or HJKL
- Restart: R
- Pause: Esc
- Zoom: Q/E, Reset camera: C
- Mute toggle: M

Repo Layout
- `cmd/game`: program entrypoint
- `internal/engine`: scenes, isometric helpers, renderer, input
- `internal/game`: level parsing, logic, scenes, SFX stubs
- `assets/maps/level1.csv`: sample level
- `assets/fonts`, `assets/sfx`: placeholders
- `scripts/`: dependency setup helpers

Level Format (CSV)
- Symbols: `#` wall, `.` floor, `@` player, `$` crate, `*` goal, `+` crate on goal
- Comma-separated per row; see `assets/maps/level1.csv`

Known Limits
- Only one sample level; no level select
- Art is basic shapes; swap with pixel art as desired
- SFX are stubbed; wire up raylib audio to play WAV/OGG

Next Steps
- Add sprite atlas + animation
- Add more levels + UI
- Undo/redo and move counter

Makefile Targets
- `make run` – run the game
- `make build` – build to `bin/iso-sokoban`
- `make test` – run logic tests only
- `make fmt` – go fmt
- `make clean` – remove build artifacts

If setup fails, run the setup script for your OS:
- Unix: `bash scripts/setup_unix.sh`
- Windows: `powershell -ExecutionPolicy Bypass -File .\\scripts\\setup_windows.ps1`
