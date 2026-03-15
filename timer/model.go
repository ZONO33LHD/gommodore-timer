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
	var lines []string

	// Title
	lines = append(lines, titleStyle.Render("GOMMODORE TIMER"))
	lines = append(lines, "")

	// Phase
	lines = append(lines, phaseStyle.Foreground(color).Render(fmt.Sprintf("-- %s --", m.phase)))
	lines = append(lines, "")

	// Time
	minutes := int(m.remaining.Minutes())
	seconds := int(m.remaining.Seconds()) % 60
	timeStr := fmt.Sprintf("%02d:%02d", minutes, seconds)
	lines = append(lines, timerStyle.Foreground(color).Render(timeStr))
	lines = append(lines, "")

	// Progress bar
	barWidth := 24
	progress := 0.0
	if m.total > 0 {
		progress = 1.0 - float64(m.remaining)/float64(m.total)
	}
	filled := int(progress * float64(barWidth))
	if filled > barWidth {
		filled = barWidth
	}
	pct := int(progress * 100)
	bar := progressBarFilled.Foreground(color).Render(strings.Repeat("#", filled)) +
		progressBarEmpty.Render(strings.Repeat(".", barWidth-filled)) +
		fmt.Sprintf(" %d%%", pct)
	lines = append(lines, bar)
	lines = append(lines, "")

	// Session info
	if m.phase == PhaseWork {
		sessionsUntilLong := m.config.LongBreakAfter - m.completedSessions
		lines = append(lines, sessionInfoStyle.Render(fmt.Sprintf("Session %d of %d until long break", m.completedSessions+1, m.completedSessions+sessionsUntilLong)))
	} else {
		lines = append(lines, sessionInfoStyle.Render("Break time - relax!"))
	}

	// State indicator
	if m.state != StateIdle {
		switch m.state {
		case StateRunning:
			lines = append(lines, lipgloss.NewStyle().Foreground(color).Render("> Running"))
		case StatePaused:
			lines = append(lines, lipgloss.NewStyle().Foreground(color).Render("|| Paused"))
		case StateDone:
			lines = append(lines, doneStyle.Foreground(color).Render("Done! Press [s] to continue"))
		}
	}

	lines = append(lines, "")

	// Separator + stats summary
	lines = append(lines, lipgloss.NewStyle().Foreground(colorMuted).Render(strings.Repeat("-", 40)))
	lines = append(lines, statsLineStyle.Render(m.stats.SummaryLine()))
	lines = append(lines, "")

	// Help
	lines = append(lines, helpStyle.Render(m.help.View(m.keys)))

	content := strings.Join(lines, "\n")

	return lipgloss.Place(m.viewWidth(), m.viewHeight(), lipgloss.Center, lipgloss.Center, content)
}

func (m Model) statsView() string {
	var lines []string

	lines = append(lines, statsOverlayTitle.Render("SESSION STATISTICS"))
	lines = append(lines, "")
	separator := lipgloss.NewStyle().Foreground(colorMuted).Render(strings.Repeat("-", 35))
	lines = append(lines, separator)
	lines = append(lines, "")
	lines = append(lines, statsOverlayItem.Render(m.stats.DetailView()))
	lines = append(lines, "")
	lines = append(lines, separator)
	lines = append(lines, "")
	lines = append(lines, helpStyle.Render("Press [tab] to return to timer"))

	content := strings.Join(lines, "\n")

	return lipgloss.Place(m.viewWidth(), m.viewHeight(), lipgloss.Center, lipgloss.Center, content)
}

func (m Model) viewWidth() int {
	if m.width > 0 {
		return m.width
	}
	return 50
}

func (m Model) viewHeight() int {
	if m.height > 0 {
		return m.height
	}
	return 24
}
