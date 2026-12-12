package application

import (
	"fmt"
	"testing"
	"time"

	"contractors-platform/backend/internal/modules/dashboard/domain"
)

func TestRemindersWalksPagesUntilThePeriodStarts(t *testing.T) {
	inPeriod := time.Date(2026, 11, 10, 18, 0, 0, 0, time.UTC).Format(time.RFC3339Nano)
	before := time.Date(2026, 10, 1, 18, 0, 0, 0, time.UTC).Format(time.RFC3339Nano)
	calls := 0
	sent, err := remindersInPeriod(func(cursor domain.ActivityCursor, limit int) ([]domain.ActivityEvent, error) {
		calls++
		if cursor.ID == "" {
			page := make([]domain.ActivityEvent, limit)
			for i := range page {
				page[i] = domain.ActivityEvent{ID: fmt.Sprintf("e%03d", i), Type: domain.ActivityReminderSent, OccurredAt: inPeriod}
			}
			return page, nil
		}
		return []domain.ActivityEvent{{ID: "old", Type: domain.ActivityReminderSent, OccurredAt: before}}, nil
	}, domain.Period{From: "2026-11-01", To: "2026-11-14"})
	if err != nil || sent != reminderPage || calls != 2 {
		t.Fatalf("sent %d calls %d err %v", sent, calls, err)
	}
}
