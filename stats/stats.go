package stats

import (
	"fmt"
	"time"
)

// Stats tracks session statistics for the current run.
type Stats struct {
	CompletedSessions int
	TotalFocusTime    time.Duration
}

// RecordSession records a completed work session.
func (s *Stats) RecordSession(duration time.Duration) {
	s.CompletedSessions++
	s.TotalFocusTime += duration
}

// SummaryLine returns a one-line summary for the bottom bar.
func (s *Stats) SummaryLine() string {
	return fmt.Sprintf("Today: %d sessions | %s focused", s.CompletedSessions, formatDuration(s.TotalFocusTime))
}

// DetailView returns a multi-line stats overlay.
func (s *Stats) DetailView() string {
	if s.CompletedSessions == 0 {
		return "No sessions completed yet."
	}
	avg := s.TotalFocusTime / time.Duration(s.CompletedSessions)
	return fmt.Sprintf(
		"Sessions completed:  %d\nTotal focus time:    %s\nAverage session:     %s",
		s.CompletedSessions,
		formatDuration(s.TotalFocusTime),
		formatDuration(avg),
	)
}

func formatDuration(d time.Duration) string {
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	if h > 0 {
		return fmt.Sprintf("%dh %02dm", h, m)
	}
	s := int(d.Seconds()) % 60
	if m > 0 {
		return fmt.Sprintf("%dm %02ds", m, s)
	}
	return fmt.Sprintf("%ds", s)
}
