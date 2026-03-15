package timer

import "github.com/charmbracelet/lipgloss"

var (
	colorWork       = lipgloss.Color("#FF6347")
	colorShortBreak = lipgloss.Color("#00C853")
	colorLongBreak  = lipgloss.Color("#2979FF")
	colorMuted      = lipgloss.Color("#888888")
	colorWhite      = lipgloss.Color("#FFFFFF")

	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorWhite).
			MarginBottom(1)

	timerStyle = lipgloss.NewStyle().
			Bold(true).
			Width(20).
			Align(lipgloss.Center)

	phaseStyle = lipgloss.NewStyle().
			Bold(true).
			Align(lipgloss.Center)

	progressBarFilled = lipgloss.NewStyle()
	progressBarEmpty  = lipgloss.NewStyle().
				Foreground(colorMuted)

	sessionInfoStyle = lipgloss.NewStyle().
				Foreground(colorMuted).
				Align(lipgloss.Center).
				MarginTop(1)

	statsLineStyle = lipgloss.NewStyle().
			Foreground(colorMuted).
			Align(lipgloss.Center)

	helpStyle = lipgloss.NewStyle().
			Foreground(colorMuted).
			MarginTop(1)

	doneStyle = lipgloss.NewStyle().
			Bold(true).
			Align(lipgloss.Center)

	statsOverlayTitle = lipgloss.NewStyle().
				Bold(true).
				Foreground(colorWhite).
				MarginBottom(1)

	statsOverlayItem = lipgloss.NewStyle().
				Foreground(colorMuted)
)

func phaseColor(p Phase) lipgloss.Color {
	switch p {
	case PhaseWork:
		return colorWork
	case PhaseShortBreak:
		return colorShortBreak
	case PhaseLongBreak:
		return colorLongBreak
	default:
		return colorWork
	}
}
