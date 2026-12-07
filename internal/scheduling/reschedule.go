package scheduling

import (
	"context"
	"sync"

	"advancedmd-token-management/internal/advancedmd"
	"advancedmd-token-management/internal/domain"
)

type RescheduleReceipt struct {
	Failure      error          `json:"-"`
	Status       string         `json:"status"`
	Outcome      string         `json:"outcome,omitempty"`
	Booking      *BookReceipt   `json:"booking,omitempty"`
	Cancellation *CancelReceipt `json:"cancellation,omitempty"`
	Message      string         `json:"message"`
}

func (s *service) Reschedule(ctx context.Context, command BookCommand) (RescheduleReceipt, error) {
	if command.BookingToken == "" {
		return RescheduleReceipt{}, categorizedError(CategoryBookingTokenRequired, "A current bookingToken is required to reschedule.")
	}
	patientID, patientIDErr := domain.ParsePatientID(command.PatientID)
	policy, err := s.appointmentTokens.verifyReschedule(command.RescheduleToken, s.now().UTC())
	if err != nil || patientIDErr != nil || patientID != policy.PatientID || policy.AppointmentTypeID == 0 {
		return RescheduleReceipt{}, invalidRescheduleTokenError()
	}
	booking, err := s.resolveBookingContext(command, policy.AppointmentTypeID)
	if err != nil {
		return RescheduleReceipt{}, err
	}
	if booking.token.MoveOf != policy.AppointmentID {
		return RescheduleReceipt{}, categorizedError(
			CategoryInvalidBookingToken,
			"This slot was not offered to move this appointment. Please check availability again with the appointment's rescheduleToken.",
		)
	}
	visit := domain.AppointmentVisitType(policy.AppointmentTypeID)
	if visit == "" || (command.VisitCategory != "" && command.VisitCategory != visit) {
		return RescheduleReceipt{}, schedulingError("The existing visit type cannot be preserved. Reload appointments or ask staff for help.")
	}
	if !booking.office.AllowsAppointmentType(policy.AppointmentTypeID, booking.token.Routing) {
		return RescheduleReceipt{}, schedulingError("The destination does not support the existing appointment type.")
	}
	var running sync.WaitGroup
	defer running.Wait()
	prepareCtx, cancelPrepare := context.WithCancel(ctx)
	defer cancelPrepare()
	originalChecked := startRead(&running, func() (struct{}, error) {
		err := s.verifyRescheduleOriginal(ctx, policy)
		if err != nil {
			cancelPrepare()
		}
		return struct{}{}, err
	})
	prepared, prepareErr := s.prepareBooking(prepareCtx, booking)
	if _, err := originalChecked(); err != nil {
		return RescheduleReceipt{}, err
	}
	if prepareErr != nil {
		return failedReplacementReceipt(prepareErr), nil
	}
	replacement, err := s.writeBooking(ctx, prepared)
	if err != nil {
		return failedReplacementReceipt(err), nil
	}
	if replacement.AppointmentID <= 0 || replacement.AppointmentID == policy.AppointmentID {
		err := categorizedError(CategoryIndeterminateWrite, "The replacement identity could not be verified. The original was not cancelled; ask staff to reconcile.")
		return RescheduleReceipt{Status: "uncertain", Outcome: string(CategoryIndeterminateWrite), Failure: err, Message: err.Error()}, nil
	}
	partial := RescheduleReceipt{Status: "partial", Booking: &replacement, Message: "The replacement is booked. The original cancellation is not confirmed. Do not book again; ask staff to reconcile."}
	if err := s.verifyRescheduleOriginal(ctx, policy); err != nil {
		partial.Outcome = string(CategoryOf(err))
		partial.Failure = err
		return partial, nil
	}
	cancellation, err := s.cancelVerifiedAppointment(ctx, advancedmd.Cancellation{AppointmentID: policy.AppointmentID}, domain.PatientAppointment{ID: policy.AppointmentID, OfficeID: policy.OfficeID, Start: policy.start}, policy.office, &cancellationTelemetry{})
	if err != nil {
		partial.Outcome = string(CategoryOf(err))
		partial.Failure = err
		return partial, nil
	}
	return RescheduleReceipt{Status: "completed", Booking: &replacement, Cancellation: &cancellation, Message: "The replacement is booked and the original appointment is cancelled."}, nil
}

func RescheduleFailureStatus(err error) string {
	switch CategoryOf(err) {
	case CategoryIndeterminateWrite, CategoryUnclassified:
		return "uncertain"
	default:
		return "failed"
	}
}

func failedReplacementReceipt(err error) RescheduleReceipt {
	message := err.Error()
	if CategoryOf(err) != CategoryUnclassified {
		message += " The original appointment was not cancelled."
	}
	return RescheduleReceipt{Status: RescheduleFailureStatus(err), Outcome: string(CategoryOf(err)), Failure: err, Message: message}
}

func (s *service) verifyRescheduleOriginal(ctx context.Context, policy appointmentTokenPolicy) error {
	read, err := s.records.ReadPatientAppointmentsForDay(ctx, advancedmd.AppointmentDayQuery{
		PatientID: string(policy.PatientID), Offices: []*domain.OfficeConfig{policy.office}, Day: policy.start,
	})
	if err != nil || !read.Complete {
		return ownershipCheckError()
	}
	for _, appointment := range read.Appointments {
		if appointment.ID == policy.AppointmentID && appointment.OfficeID == policy.OfficeID && appointment.Start.Equal(policy.start) && appointment.AppointmentTypeID == policy.AppointmentTypeID {
			return nil
		}
	}
	return categorizedError(categoryOwnershipMismatch, "The original appointment changed or no longer exists. Load appointments again before another change.")
}
