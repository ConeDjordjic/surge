package tui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/ConeDjordjic/surge/internal/engine"
	"github.com/ConeDjordjic/surge/internal/format"
	"github.com/ConeDjordjic/surge/internal/stats"
)

var (
	purple   = lipgloss.Color("#A78BFA")
	yellow   = lipgloss.Color("#FBBF24")
	gray     = lipgloss.Color("#6B7280")
	darkGray = lipgloss.Color("#4B5563")
	white    = lipgloss.Color("#F3F4F6")
	cyan     = lipgloss.Color("#22D3EE")
	green    = lipgloss.Color("#34D399")
	warmYel  = lipgloss.Color("#FCD34D")
	red      = lipgloss.Color("#F87171")

	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(purple)
	labelStyle = lipgloss.NewStyle().Foreground(gray)
	valueStyle = lipgloss.NewStyle().Foreground(white)
	dimStyle   = lipgloss.NewStyle().Foreground(darkGray)
	boldStyle  = lipgloss.NewStyle().Bold(true).Foreground(white)
	barFill    = lipgloss.NewStyle().Foreground(cyan)
	barEmpty   = lipgloss.NewStyle().Foreground(darkGray)
	okStyle    = lipgloss.NewStyle().Foreground(green)
	warnStyle  = lipgloss.NewStyle().Foreground(warmYel)
	errStyle   = lipgloss.NewStyle().Foreground(red)
)

type tickMsg time.Time

type model struct {
	eng   *engine.Engine
	snap  stats.Snapshot
	width int
}

func Run(eng *engine.Engine) error {
	m := model{eng: eng, width: 60}
	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err := p.Run()
	return err
}

func (m model) Init() tea.Cmd {
	return tick()
}

func tick() tea.Cmd {
	return tea.Tick(250*time.Millisecond, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		m.width = msg.Width
	case tickMsg:
		m.snap = m.eng.Snapshot()
		if m.snap.Done {
			return m, tea.Quit
		}
		return m, tick()
	}
	return m, nil
}

func (m model) View() string {
	s := m.snap
	cfg := m.eng.Config()
	w := min(m.width, 70)
	barWidth := max(w-35, 15)

	var b strings.Builder

	fmt.Fprintf(&b, "\n")
	fmt.Fprintf(&b, "  %s %s\n\n",
		titleStyle.Render("surge"),
		lipgloss.NewStyle().Foreground(yellow).Render("//"),
	)

	elapsed := s.Duration.Truncate(100 * time.Millisecond)
	durStr := elapsed.String()
	if cfg.Requests == 0 && cfg.Duration > 0 {
		durStr = fmt.Sprintf("%s / %s", elapsed, cfg.Duration)
	}

	fmt.Fprintf(&b, "  %s  %s\n",
		labelStyle.Render("target"),
		valueStyle.Render(cfg.URL),
	)
	fmt.Fprintf(&b, "  %s  %s  %s  %d workers  %s  %s\n",
		labelStyle.Render("method"),
		valueStyle.Render(cfg.Method),
		dimStyle.Render("|"),
		cfg.Concurrency,
		dimStyle.Render("|"),
		valueStyle.Render(durStr),
	)

	fmt.Fprintf(&b, "\n")
	fmt.Fprintf(&b, "%s\n\n", sectionLine("latency", w))

	if s.Total > 0 {
		maxLat := s.LatencyMax
		if maxLat == 0 {
			maxLat = time.Millisecond
		}

		rows := []struct {
			label string
			val   time.Duration
		}{
			{"avg", s.LatencyAvg},
			{"p50", s.LatencyP50},
			{"p90", s.LatencyP90},
			{"p95", s.LatencyP95},
			{"p99", s.LatencyP99},
			{"max", s.LatencyMax},
		}

		for _, r := range rows {
			ratio := float64(r.val) / float64(maxLat)
			filled := int(ratio * float64(barWidth))
			empty := barWidth - filled

			fmt.Fprintf(&b, "  %5s  %8s   %s%s\n",
				dimStyle.Render(r.label),
				format.Duration(r.val),
				barFill.Render(strings.Repeat("=", filled)),
				barEmpty.Render(strings.Repeat("-", empty)),
			)
		}
	} else {
		fmt.Fprintf(&b, "%s\n", dimStyle.Render("    waiting for data..."))
	}

	fmt.Fprintf(&b, "\n")
	fmt.Fprintf(&b, "%s\n\n", sectionLine("throughput", w))
	fmt.Fprintf(&b, "  %s req/s  %s  %s total  %s  %s\n",
		boldStyle.Render(format.Float(s.RPS)),
		dimStyle.Render("|"),
		valueStyle.Render(format.Int(s.Total)),
		dimStyle.Render("|"),
		valueStyle.Render(format.Bytes(s.Bytes)),
	)

	fmt.Fprintf(&b, "\n")
	fmt.Fprintf(&b, "%s\n\n", sectionLine("status codes", w))

	codes := sortedKeys(s.StatusCodes)
	codeBarW := max(barWidth-5, 10)

	for _, code := range codes {
		count := s.StatusCodes[code]
		pct := float64(count) / float64(max(s.Total, 1)) * 100

		style := okStyle
		if code >= 400 && code < 500 {
			style = warnStyle
		} else if code >= 500 {
			style = errStyle
		}

		filled := int(float64(count) / float64(max(s.Total, 1)) * float64(codeBarW))
		if filled < 1 && count > 0 {
			filled = 1
		}

		fmt.Fprintf(&b, "  %s  %8s  %5.1f%%   %s\n",
			style.Render(fmt.Sprintf("%d", code)),
			format.Int(count),
			pct,
			style.Render(strings.Repeat("=", filled)),
		)
	}

	if s.Errors > 0 {
		fmt.Fprintf(&b, "\n")
		fmt.Fprintf(&b, "%s\n\n", sectionLine("errors", w))

		for msg, count := range s.ErrorMap {
			fmt.Fprintf(&b, "  %s  %s\n",
				errStyle.Render(truncate(msg, 40)),
				dimStyle.Render(fmt.Sprintf("x%d", count)),
			)
		}
	}

	fmt.Fprintf(&b, "\n")
	fmt.Fprintf(&b, "%s\n", dimStyle.Render("  press q to stop"))

	return b.String()
}

func sectionLine(title string, width int) string {
	lineLen := max(width-len(title)-7, 10)
	return dimStyle.Render(fmt.Sprintf("  -- %s %s", title, strings.Repeat("-", lineLen)))
}

func sortedKeys(m map[int]int64) []int {
	keys := make([]int, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	return keys
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-3] + "..."
}
