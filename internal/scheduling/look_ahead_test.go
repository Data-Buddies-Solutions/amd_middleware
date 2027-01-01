package scheduling_test

import (
	"context"
	"testing"
	"time"

	"advancedmd-token-management/internal/advancedmd"
	"advancedmd-token-management/internal/advancedmd/advancedmdtest"
	"advancedmd-token-management/internal/domain"
	"advancedmd-token-management/internal/safeerrors"
	"advancedmd-token-management/internal/scheduling"
)

var lookAheadStart = time.Date(2026, 6, 3, 0, 0, 0, 0, time.UTC)

func lookAheadDay(offset int) string {
	return lookAheadStart.AddDate(0, 0, offset).Format("2006-01-02")
}

func recordsFullFor(days int) *advancedmdtest.Adapter {
	records := recordsWithSetup(testColumn(1513, 620, 1568, "09:00", "09:15", 15))
	for offset := range days {
		date := lookAheadStart.AddDate(0, 0, offset)
		records.Schedule[lookAheadDay(offset)] = scheduleRows(1513, nil, []domain.BlockHold{{
			StartDateTime: date.Add(9 * time.Hour),
			EndDateTime:   date.Add(9*time.Hour + 15*time.Minute),
		}})
	}
	return records
}

func lookAhead(records *advancedmdtest.Adapter) (scheduling.AvailabilityResponse, error) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	return scheduling.New(records, "test-secret", func() time.Time { return now }).
		List(context.Background(), plannedSearch(scheduling.ListCommand{Office: "Spring Hill", StartDate: lookAheadDay(0)}))
}

func TestListReturnsTheFirstWindowWithOpenings(t *testing.T) {
	for name, c := range map[string]struct {
		full, slots, through, reads int
	}{
		"last day of the first window":   {full: 13, slots: 1, through: 13, reads: 1},
		"first day of the second window": {full: 14, slots: 14, through: 27, reads: 2},
		"inside the second window":       {full: 20, slots: 8, through: 27, reads: 2},
		"first day of the third window":  {full: 28, slots: 14, through: 41, reads: 2},
		"last day of the third window":   {full: 41, slots: 1, through: 41, reads: 2},
	} {
		t.Run(name, func(t *testing.T) {
			records := recordsFullFor(c.full)
			result, err := lookAhead(records)
			if err != nil {
				t.Fatal(err)
			}
			if result.Outcome != scheduling.AvailabilityOutcomeFound || len(result.Slots) != c.slots || result.Slots[0].DateTime != lookAheadDay(c.full)+"T09:00" {
				t.Fatalf("outcome=%s slots=%v, want %d from %s", result.Outcome, result.Slots, c.slots, lookAheadDay(c.full))
			}
			if result.SearchedFrom != lookAheadDay(0) || result.SearchedThrough != lookAheadDay(c.through) {
				t.Fatalf("coverage %s..%s, want %s..%s", result.SearchedFrom, result.SearchedThrough, lookAheadDay(0), lookAheadDay(c.through))
			}
			if len(records.ScheduleRangeQueries) != c.reads {
				t.Fatalf("schedule reads=%d, want %d", len(records.ScheduleRangeQueries), c.reads)
			}
		})
	}
}

func TestListReadsTheRemainingWeeksOnce(t *testing.T) {
	records := recordsFullFor(42)
	result, err := lookAhead(records)
	if err != nil || result.Outcome != scheduling.AvailabilityOutcomeNoAvailability || result.SearchedThrough != lookAheadDay(41) {
		t.Fatalf("result=%#v error=%v, want none through %s", result, err, lookAheadDay(41))
	}
	queries := records.ScheduleRangeQueries
	if len(queries) != 2 ||
		queries[1].Start.Format("2006-01-02") != lookAheadDay(14) ||
		queries[1].End.Format("2006-01-02") != lookAheadDay(41) {
		t.Fatalf("schedule reads=%#v, want a second read of %s..%s", queries, lookAheadDay(14), lookAheadDay(41))
	}
}

func TestListNeverSkipsAnUnreadDayToOfferLaterOnes(t *testing.T) {
	records := recordsFullFor(28)
	records.IncompleteDays[lookAheadDay(20)] = true
	result, err := lookAhead(records)
	if err != nil {
		t.Fatal(err)
	}
	if result.Outcome != scheduling.AvailabilityOutcomeSearchIncomplete || !result.ShouldRetrySameSearch || len(result.Slots) != 0 || result.SearchedThrough != lookAheadDay(27) {
		t.Fatalf("result=%#v, want incomplete through %s", result, lookAheadDay(27))
	}
}

func TestListDoesNotReportNoneWhenTheLookAheadReadFails(t *testing.T) {
	records := recordsFullFor(14)
	records.ScheduleReadErrors[lookAheadDay(20)] = advancedmd.NewError(safeerrors.CategoryTimeout)
	if result, err := lookAhead(records); err == nil {
		t.Fatalf("result=%#v, want the failed read reported", result)
	}
	if len(records.ScheduleRangeQueries) != 2 {
		t.Fatalf("schedule reads=%d, want 2", len(records.ScheduleRangeQueries))
	}
}
