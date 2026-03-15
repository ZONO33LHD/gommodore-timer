package timer

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/ZONO33LHD/gommodore-timer/sound"
	"github.com/ZONO33LHD/gommodore-timer/stats"
)

type tickMsg time.Time

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

// Model is the Bubble Tea model for the timer.
type Model struct {
	config            Config
	phase             Phase
	state             TimerState
	remaining         time.Duration
	total             time.Duration
	completedSessions int
	stats             *stats.Stats
	keys              keyMap
	help              help.Model
	showStats         bool
	width             int
	height            int
}

// NewModel creates a new timer model with the given config.
func NewModel(cfg Config) Model {
	h := help.New()
	h.ShowAll = false
	dur := PhaseDuration(PhaseWork, cfg)
	return Model{
		config:    cfg,
		phase:     PhaseWork,
		state:     StateIdle,
		remaining: dur,
		total:     dur,
		stats:     &stats.Stats{},
		keys:      newKeyMap(),
		help:      h,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)

	case tickMsg:
		if m.state != StateRunning {
			return m, nil
		}
		m.remaining -= time.Second
		if m.remaining <= 0 {
			m.remaining = 0
			m.state = StateDone
			if m.phase == PhaseWork {
				m.stats.RecordSession(m.total)
			}
			if m.config.SoundEnabled {
				sound.Bell()
			}
			return m, nil
		}
		return m, tickCmd()
	}
	return m, nil
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Quit):
		return m, tea.Quit

	case key.Matches(msg, m.keys.Start):
		switch m.state {
		case StateIdle, StatePaused:
			m.state = StateRunning
			return m, tickCmd()
		case StateDone:
			m.advancePhase()
			m.state = StateRunning
			return m, tickCmd()
		}

	case key.Matches(msg, m.keys.Pause):
		if m.state == StateRunning {
			m.state = StatePaused
		} else if m.state == StatePaused {
			m.state = StateRunning
			return m, tickCmd()
		}

	case key.Matches(msg, m.keys.Reset):
		m.remaining = m.total
		m.state = StateIdle

	case key.Matches(msg, m.keys.Skip):
		m.advancePhase()
		m.state = StateIdle

	case key.Matches(msg, m.keys.Tab):
		m.showStats = !m.showStats
	}
	return m, nil
}

func (m *Model) advancePhase() {
	nextPhase, sessions := NextPhase(m.phase, m.completedSessions, m.config.LongBreakAfter)
	m.phase = nextPhase
	m.completedSessions = sessions
	dur := PhaseDuration(m.phase, m.config)
	m.remaining = dur
	m.total = dur
}

func (m Model) View() string {
	if m.showStats {
		return m.statsView()
	}
	return m.timerView()
}

func (m Model) timerView() string {
	color := phaseColor(m.phase)
	var b strings.Builder

	// Title
	title := titleStyle.Render("🍅 GOMMODORE TIMER")
	b.WriteString(lipgloss.PlaceHorizontal(m.viewWidth(), lipgloss.Center, title))
	b.WriteString("\n\n")

	// Phase
	phaseLine := phaseStyle.Foreground(color).Render(fmt.Sprintf("── %s ──", m.phase))
	b.WriteString(lipgloss.PlaceHorizontal(m.viewWidth(), lipgloss.Center, phaseLine))
	b.WriteString("\n\n")

	// Time
	minutes := int(m.remaining.Minutes())
	seconds := int(m.remaining.Seconds()) % 60
	timeStr := fmt.Sprintf("%02d:%02d", minutes, seconds)
	timeRendered := timerStyle.Foreground(color).Render(timeStr)
	b.WriteString(lipgloss.PlaceHorizontal(m.viewWidth(), lipgloss.Center, timeRendered))
	b.WriteString("\n\n")

	// Progress bar
	barWidth := 30
	progress := 0.0
	if m.total > 0 {
		progress = 1.0 - float64(m.remaining)/float64(m.total)
	}
	filled := int(progress * float64(barWidth))
	if filled > barWidth {
		filled = barWidth
	}
	pct := int(progress * 100)
	bar := progressBarFilled.Foreground(color).Render(strings.Repeat("█", filled)) +
		progressBarEmpty.Render(strings.Repeat("░", barWidth-filled)) +
		fmt.Sprintf("  %d%%", pct)
	b.WriteString(lipgloss.PlaceHorizontal(m.viewWidth(), lipgloss.Center, bar))
	b.WriteString("\n\n")

	// Session info
	if m.phase == PhaseWork {
		sessionsUntilLong := m.config.LongBreakAfter - m.completedSessions
		info := sessionInfoStyle.Render(fmt.Sprintf("Session %d of %d until long break", m.completedSessions+1, m.completedSessions+sessionsUntilLong))
		b.WriteString(lipgloss.PlaceHorizontal(m.viewWidth(), lipgloss.Center, info))
	} else {
		info := sessionInfoStyle.Render("Break time - relax!")
		b.WriteString(lipgloss.PlaceHorizontal(m.viewWidth(), lipgloss.Center, info))
	}
	b.WriteString("\n")

	// State indicator
	if m.state != StateIdle {
		stateStr := ""
		switch m.state {
		case StateRunning:
			stateStr = lipgloss.NewStyle().Foreground(color).Render("▶ Running")
		case StatePaused:
			stateStr = lipgloss.NewStyle().Foreground(color).Render("⏸ Paused")
		case StateDone:
			stateStr = doneStyle.Foreground(color).Render("✓ Done! Press [s] to continue")
		}
		b.WriteString(lipgloss.PlaceHorizontal(m.viewWidth(), lipgloss.Center, stateStr))
		b.WriteString("\n")
	}

	// Separator + stats summary
	separator := lipgloss.NewStyle().Foreground(colorMuted).Render(strings.Repeat("─", 40))
	b.WriteString("\n")
	b.WriteString(lipgloss.PlaceHorizontal(m.viewWidth(), lipgloss.Center, separator))
	b.WriteString("\n")
	statsLine := statsLineStyle.Render(m.stats.SummaryLine())
	b.WriteString(lipgloss.PlaceHorizontal(m.viewWidth(), lipgloss.Center, statsLine))
	b.WriteString("\n\n")

	// Help
	helpStr := helpStyle.Render(m.help.View(m.keys))
	b.WriteString(lipgloss.PlaceHorizontal(m.viewWidth(), lipgloss.Center, helpStr))
	b.WriteString("\n")

	return b.String()
}

func (m Model) statsView() string {
	var b strings.Builder

	title := statsOverlayTitle.Render("📊 SESSION STATISTICS")
	b.WriteString(lipgloss.PlaceHorizontal(m.viewWidth(), lipgloss.Center, title))
	b.WriteString("\n\n")

	separator := lipgloss.NewStyle().Foreground(colorMuted).Render(strings.Repeat("─", 35))
	b.WriteString(lipgloss.PlaceHorizontal(m.viewWidth(), lipgloss.Center, separator))
	b.WriteString("\n\n")

	detail := statsOverlayItem.Render(m.stats.DetailView())
	b.WriteString(lipgloss.PlaceHorizontal(m.viewWidth(), lipgloss.Center, detail))
	b.WriteString("\n\n")

	b.WriteString(lipgloss.PlaceHorizontal(m.viewWidth(), lipgloss.Center, separator))
	b.WriteString("\n\n")

	hint := helpStyle.Render("Press [tab] to return to timer")
	b.WriteString(lipgloss.PlaceHorizontal(m.viewWidth(), lipgloss.Center, hint))
	b.WriteString("\n")

	return b.String()
}

func (m Model) viewWidth() int {
	if m.width > 0 {
		return m.width
	}
	return 50
}
