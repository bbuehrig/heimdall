package skald

import (
	"time"
)

const quarter = 15 * time.Minute

// FloorQuarterHour rounds t down to the previous :00/:15/:30/:45 (local wall).
func FloorQuarterHour(t time.Time) time.Time {
	t = t.In(t.Location())
	t = time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), 0, 0, t.Location())
	q := (t.Minute() / 15) * 15
	return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), q, 0, 0, t.Location())
}

// CeilQuarterHour rounds t up to the next quarter-hour; exact quarters stay put.
func CeilQuarterHour(t time.Time) time.Time {
	t = t.In(t.Location())
	exact := time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), 0, 0, t.Location())
	if t.Equal(exact) && exact.Minute()%15 == 0 {
		return exact
	}
	return FloorQuarterHour(t).Add(quarter)
}

// MinutesBetween returns whole minutes between start and stop (stop after start).
func MinutesBetween(start, stop time.Time) int {
	if !stop.After(start) {
		return 0
	}
	return int(stop.Sub(start) / time.Minute)
}

// RoundMinutesUp rounds positive minute counts up to the next 15-minute block.
func RoundMinutesUp(mins int) int {
	if mins <= 0 {
		return 0
	}
	q := 15
	return ((mins + q - 1) / q) * q
}

// ExactSegmentMinutes sums exact (unrounded) duration of closed segments.
func ExactSegmentMinutes(segs []TaskSegment) int {
	total := 0
	for _, seg := range segs {
		if seg.StoppedAt == nil {
			continue
		}
		total += MinutesBetween(seg.StartedAt, *seg.StoppedAt)
	}
	return total
}

// TaskHasRunning reports whether any segment is still open.
func TaskHasRunning(t Task) bool {
	for _, seg := range t.Segments {
		if seg.StoppedAt == nil {
			return true
		}
	}
	return false
}

// ApplyTimeRounding sets StartedAt/StoppedAt to 15-min rules and Minutes when stopped.
// Used when finalizing or manually editing a TimeEntry.
func ApplyTimeRounding(e *TimeEntry) {
	e.StartedAt = FloorQuarterHour(e.StartedAt)
	if e.StoppedAt != nil {
		stop := CeilQuarterHour(*e.StoppedAt)
		if !stop.After(e.StartedAt) {
			stop = e.StartedAt.Add(quarter)
		}
		e.StoppedAt = &stop
		e.Minutes = MinutesBetween(e.StartedAt, stop)
	} else {
		e.Minutes = 0
	}
}

// BuildRoundedEntryFromSegments creates a finalized TimeEntry from exact task segments.
// Start is floored to 15 min; duration is the sum of exact segment minutes rounded up
// to 15 min; stop is start + rounded duration.
func BuildRoundedEntryFromSegments(task Task, now time.Time) (TimeEntry, error) {
	var firstStart time.Time
	closed := 0
	for _, seg := range task.Segments {
		if seg.StoppedAt == nil {
			continue
		}
		closed++
		if firstStart.IsZero() || seg.StartedAt.Before(firstStart) {
			firstStart = seg.StartedAt
		}
	}
	if closed == 0 {
		return TimeEntry{}, ErrValidation
	}
	exact := ExactSegmentMinutes(task.Segments)
	rounded := RoundMinutesUp(exact)
	if rounded == 0 {
		rounded = 15
	}
	start := FloorQuarterHour(firstStart)
	stop := start.Add(time.Duration(rounded) * time.Minute)
	return TimeEntry{
		ID:               "",
		TaskID:           task.ID,
		ProjectID:        task.ProjectID,
		CustomerID:       task.CustomerID,
		ServiceArticleID: task.ServiceArticleID,
		Title:            task.Title,
		StartedAt:        start,
		StoppedAt:        &stop,
		Minutes:          rounded,
		Billable:         true,
		CreatedAt:        now,
		UpdatedAt:        now,
	}, nil
}
