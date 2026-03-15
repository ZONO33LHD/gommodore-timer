package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ZONO33LHD/gommodore-timer/timer"
)

func main() {
	work := flag.Duration("work", 25*time.Minute, "Work session duration")
	shortBreak := flag.Duration("short-break", 5*time.Minute, "Short break duration")
	longBreak := flag.Duration("long-break", 15*time.Minute, "Long break duration")
	longBreakAfter := flag.Int("long-break-after", 4, "Work sessions before a long break")
	soundEnabled := flag.Bool("sound", true, "Enable notification sound")
	flag.Parse()

	cfg := timer.Config{
		WorkDuration:       *work,
		ShortBreakDuration: *shortBreak,
		LongBreakDuration:  *longBreak,
		LongBreakAfter:     *longBreakAfter,
		SoundEnabled:       *soundEnabled,
	}

	m := timer.NewModel(cfg)
	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
