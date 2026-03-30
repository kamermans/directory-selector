# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build & Run

```bash
go build -o dir-selector .          # Linux/macOS
go build -o dir-selector.exe .      # Windows
make all                            # Cross-compile all 6 platform variants to dist/
make clean                          # Remove dist/
```

Version is injected via `-ldflags "-X main.version=..."`. The `VERSION` variable in the Makefile is the source of truth — bump it for each release. A plain `go build` without ldflags shows `dev`.

## Architecture

Single-package (`main`) Bubbletea TUI app. Stdout is reserved for outputting the selected directory path (for shell integration like `cd "$(dir-selector ~/Workspace -f "$*")"`). All TUI rendering goes to a separate TTY/console handle.

Positional CLI args are search roots (directories/globs; default CWD if none). Initial filter text is passed with `-f` / `--filter` (space-separated AND terms, case-insensitive).

### Platform-specific files (build tags)

- **`tty_unix.go`** / **`tty_windows.go`** — `openTTY()` returns input/output files and a cleanup function. `flushConsoleInput()` is a no-op on Unix; on Windows it flushes the console input buffer and restores the original console mode so the parent shell (cmd.exe) doesn't hang.
- **`hidden_unix.go`** / **`hidden_windows.go`** — `isHidden(name, fullPath)` filters directories. On Unix nothing is hidden (dot-dirs are shown). On Windows, directories with `FILE_ATTRIBUTE_HIDDEN` or `FILE_ATTRIBUTE_SYSTEM` are hidden.

### Windows TTY strategy

On Windows, `os.Stdin` is used for TUI input (same handle as parent shell) and `CONOUT$` for output. The console input mode is saved before bubbletea runs and explicitly restored after, because bubbletea's raw mode changes are global to the console buffer. If `CONOUT$` fails (Git Bash/mintty), falls back to `os.Stdin`/`os.Stderr`.

### Key design constraint

Stdout must stay clean — only the final selected path is printed there. The TUI renders to `/dev/tty` (Unix) or `CONOUT$` (Windows). Errors go to stderr.

### Windows path handling

Bare drive letters like `D:` are normalized to `D:\` before `filepath.Abs()`, because Go resolves `D:` to the CWD on that drive rather than the drive root.
