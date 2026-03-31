package reconcileplannedtask

import (
	"strings"
	"time"

	domainsync "github.com/bluzter/ticktick-ews-bridge/internal/domain/sync"
)

func strongMatchCandidates(task domainsync.PlannedTask, candidates []domainsync.CalendarEventCandidate) []domainsync.CalendarEventCandidate {
	var matches []domainsync.CalendarEventCandidate
	for _, candidate := range candidates {
		if candidateMatchesTier1(task, candidate) || candidateMatchesTier2(task, candidate) {
			matches = append(matches, candidate)
		}
	}

	return matches
}

func candidateMatchesTier1(task domainsync.PlannedTask, candidate domainsync.CalendarEventCandidate) bool {
	return normalizeText(task.Title) != "" &&
		normalizeText(task.Title) == normalizeText(candidate.Title) &&
		sameMoment(task.StartAt, candidate.StartAt) &&
		sameMoment(task.DueAt, candidate.DueAt)
}

func candidateMatchesTier2(task domainsync.PlannedTask, candidate domainsync.CalendarEventCandidate) bool {
	return normalizeText(task.Title) != "" &&
		normalizeText(task.Title) == normalizeText(candidate.Title) &&
		sameMoment(task.StartAt, candidate.StartAt) &&
		normalizeText(task.Description) != "" &&
		normalizeText(task.Description) == normalizeText(candidate.Description)
}

func normalizeText(value string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.TrimSpace(value)), " "))
}

func sameMoment(left, right time.Time) bool {
	if left.IsZero() || right.IsZero() {
		return false
	}

	return left.UTC().Equal(right.UTC())
}

func candidateSearchWindow(task domainsync.PlannedTask) (time.Time, time.Time) {
	first := firstNonZero(task.StartAt, task.DueAt)
	last := lastNonZero(task.StartAt, task.DueAt)

	if first.IsZero() {
		return time.Time{}, time.Time{}
	}

	location := first.Location()
	startOfDay := time.Date(first.Year(), first.Month(), first.Day(), 0, 0, 0, 0, location)
	endOfDay := time.Date(last.Year(), last.Month(), last.Day(), 0, 0, 0, 0, last.Location()).Add(24 * time.Hour)
	return startOfDay, endOfDay
}

func firstNonZero(values ...time.Time) time.Time {
	for _, value := range values {
		if !value.IsZero() {
			return value
		}
	}
	return time.Time{}
}

func lastNonZero(values ...time.Time) time.Time {
	for i := len(values) - 1; i >= 0; i-- {
		if !values[i].IsZero() {
			return values[i]
		}
	}
	return time.Time{}
}
