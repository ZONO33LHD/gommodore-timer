package timer

import "time"

// Phase represents the type of timer phase.
type Phase int

const (
	PhaseWork Phase = iota
	PhaseShortBreak
	PhaseLongBreak
)

func (p Phase) String() string {
	switch p {
	case PhaseWork:
		return "WORK SESSION"
	case PhaseShortBreak:
		return "SHORT BREAK"
	case PhaseLongBreak:
		return "LONG BREAK"
	default:
		return "UNKNOWN"
	}
}

// TimerState represents the current state of the timer.
type TimerState int

const (
	StateIdle TimerState = iota
	StateRunning
	StatePaused
	StateDone
)

// Config holds the timer configuration from CLI flags.
type Config struct {
	WorkDuration       time.Duration
	ShortBreakDuration time.Duration
	LongBreakDuration  time.Duration
	LongBreakAfter     int
	SoundEnabled       bool
}

// DefaultConfig returns the default timer configuration.
func DefaultConfig() Config {
	return Config{
		WorkDuration:       25 * time.Minute,
		ShortBreakDuration: 5 * time.Minute,
		LongBreakDuration:  15 * time.Minute,
		LongBreakAfter:     4,
		SoundEnabled:       true,
	}
}

// NextPhase determines the next phase given the current phase and completed work sessions.
func NextPhase(current Phase, completedSessions int, longBreakAfter int) (Phase, int) {
	switch current {
	case PhaseWork:
		completedSessions++
		if completedSessions >= longBreakAfter {
			return PhaseLongBreak, completedSessions
		}
		return PhaseShortBreak, completedSessions
	case PhaseShortBreak:
		return PhaseWork, completedSessions
	case PhaseLongBreak:
		return PhaseWork, 0
	default:
		return PhaseWork, completedSessions
	}
}

// PhaseDuration returns the duration for a given phase based on config.
func PhaseDuration(phase Phase, cfg Config) time.Duration {
	switch phase {
	case PhaseWork:
		return cfg.WorkDuration
	case PhaseShortBreak:
		return cfg.ShortBreakDuration
	case PhaseLongBreak:
		return cfg.LongBreakDuration
	default:
		return cfg.WorkDuration
	}
}
