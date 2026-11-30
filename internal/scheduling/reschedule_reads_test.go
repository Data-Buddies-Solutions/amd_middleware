package scheduling_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"advancedmd-token-management/internal/advancedmd"
	"advancedmd-token-management/internal/advancedmd/advancedmdtest"
	"advancedmd-token-management/internal/domain"
	"advancedmd-token-management/internal/safeerrors"
	"advancedmd-token-management/internal/scheduling"
)

type originalCheckOverlap struct {
	*advancedmdtest.Adapter
	demographicsStarted chan struct{}
	demographicsOnce    sync.Once
	originalChecks      int
}

func (r *originalCheckOverlap) GetPatientDemographics(ctx context.Context, patientID string) (domain.PatientDemographics, error) {
	r.demographicsOnce.Do(func() { close(r.demographicsStarted) })
	return r.Adapter.GetPatientDemographics(ctx, patientID)
}

func (r *originalCheckOverlap) ReadPatientAppointmentsForDay(ctx context.Context, query advancedmd.AppointmentDayQuery) (advancedmd.AppointmentRead, error) {
	r.originalChecks++
	if r.originalChecks == 1 {
		select {
		case <-r.demographicsStarted:
		case <-time.After(2 * time.Second):
			return advancedmd.AppointmentRead{}, errors.New("the original check ran before the booking reads")
		}
	}
	return r.Adapter.ReadPatientAppointmentsForDay(ctx, query)
}

func TestRescheduleChecksTheOriginalWhileTheBookingReadsRun(t *testing.T) {
	records, command, _ := rescheduleFixture(t)
	overlap := &originalCheckOverlap{Adapter: records, demographicsStarted: make(chan struct{})}

	result, err := scheduling.New(overlap, "test-booking-secret", mutationTestNow).Reschedule(context.Background(), command)

	if err != nil || result.Status != "completed" || len(records.Bookings) != 1 || len(records.Cancellations) != 1 {
		t.Fatalf("result=%+v err=%v writes=%d/%d", result, err, len(records.Bookings), len(records.Cancellations))
	}
}

func TestRescheduleReportsAMissingOriginalBeforeABookingReadFailure(t *testing.T) {
	records, command, _ := rescheduleFixture(t)
	records.AppointmentResults["12345"] = appointmentResult(nil, true)
	records.DemographicErrors["12345"] = advancedmd.NewError(safeerrors.CategoryUnavailable)

	result, err := scheduling.New(records, "test-booking-secret", mutationTestNow).Reschedule(context.Background(), command)

	if got := scheduling.CategoryOf(err); got != "ownership_mismatch" || result.Status != "" {
		t.Fatalf("result=%+v err=%v category=%q, want the ownership refusal", result, err, got)
	}
	if len(records.Bookings) != 0 || len(records.Cancellations) != 0 {
		t.Fatalf("writes=%d/%d, want none", len(records.Bookings), len(records.Cancellations))
	}
}
