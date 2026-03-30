# dir-selector

A terminal UI for quickly navigating to subdirectories.

## Installation

Download the binary for your platform from [GitHub Releases](../../releases), then place it somewhere in your `PATH`.

**macOS note:** Remove the quarantine attribute before running:

```bash
xattr -d com.apple.quarantine dir-selector
chmod +x dir-selector
```

### Shell integration

Since a child process cannot change the parent shell's directory, `dir-selector` prints the selected path to stdout. Use `-f` with `"$*"` (or the shell equivalent) so extra words become the initial filter (e.g. `ds terraform imageengine`).

**Bash / Zsh** (Linux, macOS) — add to `~/.bashrc` or `~/.zshrc`:

```bash
ds() { cd "$(dir-selector ~/Workspace -f "$*")"; }
```

**Fish** — add to `~/.config/fish/functions/ds.fish`:

```fish
function ds
  set -l dir (dir-selector ~/Workspace -f (string join ' ' -- $argv))
  if test -n "$dir"
    cd "$dir"
  end
end
```

**PowerShell** (Windows) — add to `$PROFILE`:

```powershell
function ds {
  $dir = & dir-selector.exe $HOME\Workspace -f ($args -join ' ')
  if ($dir) { Set-Location "$dir" }
}
```

**Git Bash** (Windows) — add to `~/.bashrc`:

```bash
ds() { cd "$(dir-selector.exe ~/Workspace -f "$*" | tr -d '\r')"; }
```

**cmd.exe** (Windows) — create a `ds.bat` in your PATH:

```batch
@echo off
dir-selector.exe %USERPROFILE%\Workspace -f "%*" > %TEMP%\ds_result.txt
for /f "usebackq delims=" %%d in ("%TEMP%\ds_result.txt") do cd /d "%%d"
del %TEMP%\ds_result.txt 2>nul
```

Then type `ds` to pick a directory, or `ds terraform ie` to start with that filter.

## Usage

```bash
dir-selector                          # Pick from current directory
dir-selector ~/Workspace              # Pick from ~/Workspace
dir-selector ~/Work ~/Projects        # Pick from multiple directories
dir-selector ~/Downloads/*            # Pick from subdirs of each child in ~/Downloads
dir-selector "~/Work/*/src"           # Glob: pick from src/ dirs across projects
dir-selector ~/Workspace -f "foo bar" # Start with filter "foo bar" (revise with Backspace)
```

Positional arguments are directories or glob patterns (tilde and globs supported). Use **`-f` / `--filter`** for the initial filter string; whitespace splits terms, and all terms must match (AND), case-insensitive, same as typing in the UI.

### Flags

| Flag | Description |
|------|-------------|
| `-h`, `--help` | Show help message |
| `-v`, `--version` | Print version and exit |
| `-f`, `--filter` | Initial filter text (space-separated AND terms) |
| `--hide-dotfiles` | Hide directories starting with a dot |

### Controls

| Key | Action |
|-----|--------|
| ↑/↓ | Navigate list |
| PgUp/PgDn | Page up/down |
| Type | Filter by substring (case-insensitive); spaces separate AND terms |
| Backspace | Remove filter characters |
| Enter | Select directory (prints path to stdout) |
| Esc / Ctrl-C | Cancel (exit code 1, no output) |

## Building from source

Requires Go 1.25+

```bash
go build -o dir-selector      # Linux / macOS
go build -o dir-selector.exe  # Windows
```

Or use the Makefile to cross-compile all platforms:

```bash
make all    # Build all variants
make clean  # Remove build artifacts
```
