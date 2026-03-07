# dir-selector

A terminal UI for quickly navigating to subdirectories.

## Usage

```bash
# Run in current directory
dir-selector

# Run in a specific directory
dir-selector ~/Workspace

# Search multiple directories
dir-selector ~/Workspace ~/Projects ~/Code
```

### Controls

| Key | Action |
|-----|--------|
| ↑/↓ | Navigate list |
| Type | Filter by substring (case-insensitive) |
| Backspace | Remove filter characters |
| Enter | Select directory (prints path to stdout) |
| Esc / Ctrl-C | Cancel (exit code 1, no output) |

## Shell Integration

Since a child process cannot change the parent shell's directory, `dir-selector` prints the selected path to stdout. Use one of the following methods to integrate with your shell.

### Option 1: Alias (simplest)

Add to your `~/.bashrc` or `~/.zshrc`:

```bash
alias ds='cd "$(dir-selector ~/Workspace)"'
```

Then use `ds` to open the selector and cd into your choice.

### Option 2: Shell Function

For more control (e.g., handling empty selection):

```bash
# Bash / Zsh
ds() {
  local dir
  dir="$(dir-selector ~/Workspace)"
  if [ -n "$dir" ]; then
    cd "$dir"
  fi
}
```

### Option 3: Keybinding

Bind a key combination to trigger the selector:

**Bash:**
```bash
# Ctrl+G to open directory selector
bind -x '"\C-g": cd "$(dir-selector ~/Workspace)"'
```

**Zsh:**
```zsh
# Ctrl+G to open directory selector
function _dir_selector_widget() {
  local dir
  dir="$(dir-selector ~/Workspace)"
  if [ -n "$dir" ]; then
    cd "$dir"
    zle reset-prompt
  fi
}
zle -N _dir_selector_widget
bindkey '^g' _dir_selector_widget
```

### Option 4: Fish Shell

```fish
# Add to ~/.config/fish/functions/ds.fish
function ds
  set -l dir (dir-selector ~/Workspace)
  if test -n "$dir"
    cd $dir
  end
end
```

Or as a keybinding in `~/.config/fish/config.fish`:
```fish
bind \cg 'set -l dir (dir-selector ~/Workspace); test -n "$dir"; and cd $dir; commandline -f repaint'
```

## Installation

Requires Go 1.25+

### Linux / macOS

```bash
go build -o dir-selector

# Move to a directory in your PATH
mv dir-selector ~/.local/bin/
# or
sudo mv dir-selector /usr/local/bin/
```

### Windows

```powershell
go build -o dir-selector.exe

# Move to a directory in your PATH, e.g.:
Move-Item dir-selector.exe "$env:LOCALAPPDATA\Programs\"
```

### Windows Shell Integration

**PowerShell** — add to your `$PROFILE`:

```powershell
function ds {
  $dir = & dir-selector.exe $HOME\Workspace
  if ($dir) { Set-Location $dir }
}
```

**Git Bash** — add to your `~/.bashrc`:

```bash
alias ds='cd "$(dir-selector.exe ~/Workspace 2>/dev/null | tr -d "\r")"'
```

**cmd.exe** — create a `ds.bat` somewhere in your PATH:

```batch
@echo off
dir-selector.exe %USERPROFILE%\Workspace > %TEMP%\ds_result.txt
for /f "usebackq delims=" %%d in ("%TEMP%\ds_result.txt") do cd /d "%%d"
del %TEMP%\ds_result.txt 2>nul
```
