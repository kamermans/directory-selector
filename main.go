package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	flag "github.com/spf13/pflag"
)

var version = "dev"

// Styles - initialized in main() with proper renderer
var (
	selectedStyle lipgloss.Style
	normalStyle   lipgloss.Style
	filterStyle   lipgloss.Style
	dimStyle      lipgloss.Style
)

type model struct {
	directories []string // all directory full paths
	filtered    []string // directories matching filter (full paths)
	cursor      int      // index in filtered list
	filter      string   // current filter text
	selected    string   // chosen directory path
	cancelled   bool     // true if user cancelled
	height      int      // terminal height
	offset      int      // scroll offset for viewport
}

func expandTilde(path string) (string, error) {
	if path == "~" || strings.HasPrefix(path, "~/") || strings.HasPrefix(path, `~\`) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("cannot expand ~: %w", err)
		}
		return filepath.Join(home, path[1:]), nil
	}
	return path, nil
}

func expandArgs(args []string) ([]string, error) {
	var expanded []string
	for _, arg := range args {
		arg, err := expandTilde(arg)
		if err != nil {
			return nil, err
		}
		if strings.ContainsAny(arg, "*?[") {
			matches, err := filepath.Glob(arg)
			if err != nil {
				return nil, fmt.Errorf("invalid glob pattern %s: %w", arg, err)
			}
			for _, m := range matches {
				info, err := os.Stat(m)
				if err == nil && info.IsDir() {
					expanded = append(expanded, m)
				}
			}
		} else {
			expanded = append(expanded, arg)
		}
	}
	return expanded, nil
}

func initialModel(searchDirs []string, hideDotfiles bool) (model, error) {
	// If no directories provided, use current working directory
	if len(searchDirs) == 0 {
		cwd, err := os.Getwd()
		if err != nil {
			return model{}, err
		}
		searchDirs = []string{cwd}
	}

	searchDirs, err := expandArgs(searchDirs)
	if err != nil {
		return model{}, err
	}

	var dirs []string
	for _, searchDir := range searchDirs {
		// On Windows, bare drive letters like "D:" resolve to the CWD on
		// that drive rather than the drive root. Append a separator so
		// "D:" becomes "D:\".
		if runtime.GOOS == "windows" && len(searchDir) == 2 && searchDir[1] == ':' {
			searchDir += string(filepath.Separator)
		}

		// Resolve to absolute path
		absDir, err := filepath.Abs(searchDir)
		if err != nil {
			continue
		}

		info, err := os.Stat(absDir)
		if err != nil || !info.IsDir() {
			continue
		}

		entries, err := os.ReadDir(absDir)
		if err != nil {
			continue
		}

		for _, entry := range entries {
			if !entry.IsDir() || isHidden(entry.Name(), filepath.Join(absDir, entry.Name())) {
				continue
			}
			if hideDotfiles && strings.HasPrefix(entry.Name(), ".") {
				continue
			}
			dirs = append(dirs, filepath.Join(absDir, entry.Name()))
		}
	}

	sort.Slice(dirs, func(i, j int) bool {
		return strings.ToLower(filepath.Base(dirs[i])) < strings.ToLower(filepath.Base(dirs[j]))
	})

	return model{
		directories: dirs,
		filtered:    dirs,
	}, nil
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.height = msg.Height
		m.updateOffset()

	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC, tea.KeyEsc:
			m.cancelled = true
			return m, tea.Quit

		case tea.KeyEnter:
			if len(m.filtered) > 0 && m.cursor < len(m.filtered) {
				m.selected = m.filtered[m.cursor]
			}
			return m, tea.Quit

		case tea.KeyUp:
			if m.cursor > 0 {
				m.cursor--
				m.updateOffset()
			}

		case tea.KeyDown:
			if m.cursor < len(m.filtered)-1 {
				m.cursor++
				m.updateOffset()
			}

		case tea.KeyPgUp:
			visible := m.visibleLines()
			m.cursor -= visible
			m.offset -= visible
			if m.cursor < 0 {
				m.cursor = 0
			}
			if m.offset < 0 {
				m.offset = 0
			}
			m.updateOffset()

		case tea.KeyPgDown:
			visible := m.visibleLines()
			m.cursor += visible
			m.offset += visible
			if m.cursor >= len(m.filtered) {
				m.cursor = max(0, len(m.filtered)-1)
			}
			if m.offset > m.cursor {
				m.offset = m.cursor
			}
			m.updateOffset()

		case tea.KeyBackspace:
			if len(m.filter) > 0 {
				m.filter = m.filter[:len(m.filter)-1]
				m.applyFilter()
			}

		case tea.KeyRunes:
			m.filter += string(msg.Runes)
			m.applyFilter()
		}
	}

	return m, nil
}

// visibleLines returns how many directory lines can be shown
func (m model) visibleLines() int {
	// Reserve lines for: header, separator, footer separator, footer help
	reserved := 4
	available := m.height - reserved
	if available < 1 {
		available = 10 // fallback
	}
	return available
}

// updateOffset adjusts scroll offset to keep cursor visible
func (m *model) updateOffset() {
	visible := m.visibleLines()

	// Scroll up if cursor is above viewport
	if m.cursor < m.offset {
		m.offset = m.cursor
	}

	// Scroll down if cursor is below viewport
	if m.cursor >= m.offset+visible {
		m.offset = m.cursor - visible + 1
	}
}

func (m *model) applyFilter() {
	if m.filter == "" {
		m.filtered = m.directories
	} else {
		var filtered []string
		lowerFilter := strings.ToLower(m.filter)
		for _, dir := range m.directories {
			// Filter by directory name, not full path
			name := filepath.Base(dir)
			if strings.Contains(strings.ToLower(name), lowerFilter) {
				filtered = append(filtered, dir)
			}
		}
		m.filtered = filtered
	}

	// Reset cursor if out of bounds
	if m.cursor >= len(m.filtered) {
		m.cursor = max(0, len(m.filtered)-1)
	}

	// Reset offset and update viewport
	m.offset = 0
	m.updateOffset()
}

func (m model) View() string {
	var b strings.Builder

	// Header with filter and count
	b.WriteString(dimStyle.Render("Filter: "))
	if m.filter == "" {
		b.WriteString(dimStyle.Render("(type to filter)"))
	} else {
		b.WriteString(filterStyle.Render(m.filter))
	}
	b.WriteString(dimStyle.Render(fmt.Sprintf("  [%d/%d]", m.cursor+1, len(m.filtered))))
	b.WriteString("\n")
	b.WriteString(dimStyle.Render(strings.Repeat("─", 40)))
	b.WriteString("\n")

	// Directory list (only visible portion)
	if len(m.filtered) == 0 {
		b.WriteString(dimStyle.Render("  No matching directories"))
		b.WriteString("\n")
	} else {
		visible := m.visibleLines()
		showUp := m.offset > 0
		if showUp {
			visible--
		}
		showDown := m.offset+visible < len(m.filtered)
		if showDown {
			visible--
		}
		end := m.offset + visible
		if end > len(m.filtered) {
			end = len(m.filtered)
		}

		if showUp {
			b.WriteString(dimStyle.Render("  ↑ more above"))
			b.WriteString("\n")
		}

		for i := m.offset; i < end; i++ {
			fullPath := m.filtered[i]
			displayName := filepath.Base(filepath.Dir(fullPath)) + "/" + filepath.Base(fullPath)
			if i == m.cursor {
				b.WriteString(selectedStyle.Render("▸ " + displayName))
			} else {
				b.WriteString(normalStyle.Render("  " + displayName))
			}
			b.WriteString("\n")
		}

		if showDown {
			b.WriteString(dimStyle.Render("  ↓ more below"))
			b.WriteString("\n")
		}
	}

	// Footer
	b.WriteString(dimStyle.Render(strings.Repeat("─", 40)))
	b.WriteString("\n")
	b.WriteString(dimStyle.Render("↑/↓: navigate • PgUp/PgDn: page • enter: select • esc: cancel"))

	return b.String()
}

func main() {
	// Define flags
	showVersion := flag.BoolP("version", "v", false, "Print version and exit")
	showHelp := flag.BoolP("help", "h", false, "Show help message")
	hideDotfiles := flag.Bool("hide-dotfiles", false, "Hide directories starting with a dot")

	// Custom usage message
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, `dir-selector - Interactive directory picker for shell navigation

Usage:
  dir-selector [flags] [directory...]

Arguments:
  directory    One or more directories or glob patterns to search (default: current directory)
               Tilde (~) is expanded to the home directory. Glob patterns (*, ?, [)
               are expanded to matching directories. Non-directory arguments are ignored.

Flags:
  -h, --help            Show this help message
  -v, --version         Print version and exit
      --hide-dotfiles   Hide directories starting with a dot

Controls:
  ↑/↓          Navigate the list
  PgUp/PgDn    Page up/down
  Type         Filter directories by substring
  Backspace    Remove filter characters
  Enter        Select directory (prints path to stdout)
  Esc/Ctrl-C   Cancel (exit code 1)

Shell Integration (add to your shell profile):
  Bash/Zsh:    alias ds='cd "$(dir-selector ~/Workspace)"'
  PowerShell:  function ds { $d = dir-selector.exe ~\Workspace; if ($d) { Set-Location $d } }

Examples:
  dir-selector                          # Pick from current directory
  dir-selector ~/Workspace              # Pick from ~/Workspace
  dir-selector ~/Work ~/Projects        # Pick from multiple directories
  dir-selector ~/Downloads/*            # Pick from subdirs of each child in ~/Downloads
  dir-selector "~/Work/*/src"           # Glob: pick from src/ dirs across projects
`)
	}

	flag.Parse()

	if *showHelp {
		flag.Usage()
		os.Exit(0)
	}

	if *showVersion {
		fmt.Printf("dir-selector %s\n", version)
		os.Exit(0)
	}

	// Open TTY/console for TUI rendering so stdout stays clean for shell integration
	ttyIn, ttyOut, closeTTY, err := openTTY()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening TTY: %v\n", err)
		os.Exit(1)
	}
	defer closeTTY()

	// Initialize styles with a renderer that uses the tty for color detection
	renderer := lipgloss.NewRenderer(ttyOut)
	selectedStyle = renderer.NewStyle().
		Foreground(lipgloss.Color("170")).
		Bold(true)
	normalStyle = renderer.NewStyle().
		Foreground(lipgloss.Color("252"))
	filterStyle = renderer.NewStyle().
		Foreground(lipgloss.Color("205"))
	dimStyle = renderer.NewStyle().
		Foreground(lipgloss.Color("240"))

	// Use remaining args as directories to search
	m, err := initialModel(flag.Args(), *hideDotfiles)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if len(m.directories) == 0 {
		fmt.Fprintf(os.Stderr, "No directories found\n")
		os.Exit(1)
	}

	p := tea.NewProgram(m,
		tea.WithAltScreen(),
		tea.WithInput(ttyIn),
		tea.WithOutput(ttyOut),
	)
	finalModel, err := p.Run()
	flushConsoleInput()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fm := finalModel.(model)
	if fm.cancelled || fm.selected == "" {
		os.Exit(1)
	}

	// Print selected path to stdout for shell integration
	fmt.Println(fm.selected)
}
