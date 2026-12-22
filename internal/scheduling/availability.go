package scheduling

import (
	"context"
	"fmt"
	"log"
	"slices"
	"time"

	"advancedmd-token-management/internal/advancedmd"
	"advancedmd-token-management/internal/domain"
	"advancedmd-token-management/internal/insurance"
)

const (
	availabilityWindowDays = 14
	availabilitySearchDays = 3 * availabilityWindowDays
)

type ListCommand struct {
	PatientID       string `json:"patientId,omitempty"`
	VisitType       string `json:"visitType,omitempty"`
	StartDate       string `json:"startDate,omitempty"`
	Office          string `json:"office"`
	DOB             string `json:"dob,omitempty"`
	InsurancePlanID string `json:"insurancePlanId,omitempty"`
	RescheduleToken string `json:"rescheduleToken,omitempty"`
}

type moveSearch struct {
	appointmentID     int
	appointmentTypeID int
	doctorKey         string
	needsStaff        bool
}

func (s *service) List(ctx context.Context, command ListCommand) (AvailabilityResponse, error) {
	patientID, err := domain.ParsePatientID(command.PatientID)
	if err != nil {
		return AvailabilityResponse{}, schedulingError(err.Error())
	}
	if patientID == "" {
		return AvailabilityResponse{}, schedulingError("patientId is required")
	}
	if command.RescheduleToken == "" && command.InsurancePlanID == "" {
		return AvailabilityResponse{}, schedulingError("insurancePlanId is required to search for a new visit. Send rescheduleToken to move an appointment.")
	}
	var move moveSearch
	if command.RescheduleToken != "" {
		command, move, err = s.bindMoveSearch(command, patientID)
		if err != nil {
			return AvailabilityResponse{}, err
		}
		if move.needsStaff {
			return moveNeedsStaffResponse(command.StartDate, moveUnconfirmedMessage), nil
		}
	}
	return s.list(ctx, command, patientID, move)
}

func (s *service) bindMoveSearch(command ListCommand, patientID domain.PatientID) (ListCommand, moveSearch, error) {
	policy, err := s.appointmentTokens.verifyReschedule(command.RescheduleToken, s.now().UTC())
	if err != nil || patientID != policy.PatientID {
		return command, moveSearch{}, invalidRescheduleTokenError()
	}
	visit := domain.AppointmentVisitType(policy.AppointmentTypeID)
	planGated := command.InsurancePlanID != ""
	if visit == "" || (!planGated && policy.DoctorKey == "") {
		return command, moveSearch{needsStaff: true}, nil
	}
	if command.VisitType != "" && command.VisitType != visit {
		return command, moveSearch{}, schedulingError("visitType does not match the appointment being moved. A move keeps its visit type.")
	}
	command.VisitType = visit
	if planGated {
		if command.Office == "" {
			command.Office = policy.OfficeID
		}
		return command, moveSearch{appointmentID: policy.AppointmentID, appointmentTypeID: policy.AppointmentTypeID}, nil
	}
	if command.Office != "" {
		office, err := domain.ResolveOffice(command.Office)
		if err != nil {
			return command, moveSearch{}, schedulingError(err.Error())
		}
		if office.ID != policy.OfficeID {
			return command, moveSearch{}, schedulingError("office does not match the appointment being moved. Send insurancePlanId to search another office.")
		}
	}
	command.Office = policy.OfficeID
	return command, moveSearch{appointmentID: policy.AppointmentID, appointmentTypeID: policy.AppointmentTypeID, doctorKey: policy.DoctorKey}, nil
}

func (s *service) list(ctx context.Context, command ListCommand, patientID domain.PatientID, move moveSearch) (AvailabilityResponse, error) {
	empty := AvailabilityResponse{}
	now := s.now()
	nowEastern := now.In(eastern)
	requestedDate := command.StartDate
	if requestedDate == "" {
		requestedDate = nowEastern.AddDate(0, 0, 1).Format("2006-01-02")
	}

	startDate, err := time.Parse("2006-01-02", requestedDate)
	if err != nil {
		return empty, schedulingError("Invalid date format. Use YYYY-MM-DD.")
	}
	dob, err := domain.ParseDOB(command.DOB, now)
	if err != nil {
		return empty, schedulingError(err.Error())
	}

	if startDate.Format("2006-01-02") <= nowEastern.Format("2006-01-02") {
		return empty, schedulingError("Same-day and past-date appointments are not available. Please search for tomorrow or later.")
	}
	searchStartDate := startDate.Format("2006-01-02")
	maxDate := startDate.AddDate(0, 0, availabilityWindowDays-1)

	office, err := domain.ResolveOffice(command.Office)
	if err != nil {
		return empty, schedulingError(err.Error())
	}
	policy := newSchedulingPolicy(office, now)
	if command.VisitType != "" && !domain.ValidVisitType(command.VisitType) {
		return empty, schedulingError("visitType must be medical or routine_vision")
	}
	var plan *insurance.InsuranceDecision
	if command.InsurancePlanID != "" {
		if command.VisitType == "" {
			return empty, schedulingError("visitType is required with insurancePlanId")
		}
		decision := insurance.DecidePlan(command.InsurancePlanID, command.VisitType, office, dob, now)
		if !decision.CanSchedule {
			return insuranceNotClearedResponse(requestedDate, decision), nil
		}
		plan = &decision
	}
	unsupportedVisit := func() AvailabilityResponse {
		return AvailabilityResponse{
			Status: AvailabilityStatusSuccess, Outcome: AvailabilityOutcomeNoEligibleProviders,
			RequestedDate: requestedDate, NextAction: AvailabilityNextActionAskDifferentPreferences,
			Slots: []AvailabilitySlotOption{}, Message: "This office or routing does not support the requested visit type.",
		}
	}
	if !office.SupportsVisit(command.VisitType) {
		return unsupportedVisit(), nil
	}
	if age, ok := dob.AgeOn(nowEastern); ok && command.VisitType == domain.AppointmentVisitRoutineVision && routineVisionTooYoung(office, age) {
		return empty, schedulingError(office.RoutineVisionMinimumAge.Message)
	}

	routing := office.SchedulingRouting(domain.VisitRouting(command.VisitType), dob, now)
	if move.appointmentID != 0 && !office.AllowsAppointmentType(move.appointmentTypeID, routing) {
		return moveNeedsStaffResponse(requestedDate, moveTypeNotAllowedMessage), nil
	}

	setup, err := s.schedulerSetup(ctx, now.UTC())
	if err != nil {
		log.Printf("availability: scheduler setup failed category=%s", advancedmd.CategoryOf(err))
		return empty, providerError(
			err,
			"Failed to load scheduler configuration from AdvancedMD. Please try again.",
		)
	}

	allowedColumns := policy.EligibleColumns(setup.Columns, routing, dob)
	if plan != nil {
		allowedColumns = columnsForProviders(office, allowedColumns, plan.AllowedProviders)
	}
	if move.doctorKey != "" {
		allowedColumns = columnsForDoctor(office, allowedColumns, move.doctorKey)
	}
	if move.appointmentID != 0 {
		typed := columnsForAppointmentType(office, allowedColumns, move.appointmentTypeID)
		if len(typed) == 0 && len(allowedColumns) > 0 {
			return moveNeedsStaffResponse(requestedDate, moveTypeNotAllowedMessage), nil
		}
		allowedColumns = typed
	}
	if len(allowedColumns) == 0 {
		return AvailabilityResponse{
			Status:                AvailabilityStatusSuccess,
			Outcome:               AvailabilityOutcomeNoEligibleProviders,
			AvailabilityFound:     false,
			RequestedDate:         requestedDate,
			ShouldRetrySameSearch: false,
			NextAction:            AvailabilityNextActionAskDifferentPreferences,
			Message:               "No eligible providers found for this office, routing, and DOB.",
			Slots:                 []AvailabilitySlotOption{},
		}, nil
	}

	inventory, err := s.readInventory(ctx, allowedColumns, startDate, maxDate)
	if err != nil {
		return empty, providerError(err, "Appointment scheduling is temporarily unavailable. Please try again.")
	}
	search := windowSearch{office: office, policy: policy, columns: allowedColumns}
	found := search.window(inventory, startDate, maxDate)
	if found.empty() {
		horizon := startDate.AddDate(0, 0, availabilitySearchDays-1)
		inventory, err = s.readInventory(ctx, allowedColumns, maxDate.AddDate(0, 0, 1), horizon)
		if err != nil {
			return empty, providerError(err, "Appointment scheduling is temporarily unavailable. Please try again.")
		}
		for found.empty() && maxDate.Before(horizon) {
			windowStart := maxDate.AddDate(0, 0, 1)
			maxDate = maxDate.AddDate(0, 0, availabilityWindowDays)
			found = search.window(inventory, windowStart, maxDate)
		}
	}
	searchEndDate := maxDate.Format("2006-01-02")

	if found.unavailableDataChecks > 0 {
		return incompleteResponse(requestedDate, searchStartDate, searchEndDate, found.unavailableDataChecks), nil
	}
	if found.empty() {
		return noneResponse(requestedDate, searchStartDate, searchEndDate), nil
	}

	tokenIssuedAt := s.now().UTC()
	slots, tokenExpiresAt, err := s.signSlots(found.slots, office, routing, dob, slotClaims{patientID: patientID, moveOf: move.appointmentID}, tokenIssuedAt)
	if err != nil {
		return empty, schedulingError("Failed to create booking tokens: " + err.Error())
	}
	return AvailabilityResponse{
		Status:                AvailabilityStatusSuccess,
		Outcome:               AvailabilityOutcomeFound,
		AvailabilityFound:     true,
		RequestedDate:         requestedDate,
		ShouldRetrySameSearch: false,
		NextAction:            availabilityNextActionOfferSlots,
		SearchedFrom:          searchStartDate,
		SearchedThrough:       searchEndDate,
		BookingTokenExpiresAt: tokenExpiresAt.Format(time.RFC3339),
		Slots:                 slots,
	}, nil
}

type windowSearch struct {
	office  *domain.OfficeConfig
	policy  schedulingPolicy
	columns []domain.SchedulerColumn
}

type windowResult struct {
	slots                 []AvailabilitySlotOption
	unavailableDataChecks int
}

func (r windowResult) empty() bool {
	return len(r.slots) == 0 && r.unavailableDataChecks == 0
}

func (w windowSearch) window(inventory map[string]domain.ScheduleReadResult, start, end time.Time) windowResult {
	var result windowResult
	for _, column := range w.columns {
		if !column.HasUsableSchedule() {
			result.unavailableDataChecks++
		}
	}
	for day := start; !day.After(end); day = day.AddDate(0, 0, 1) {
		read := inventory[day.Format("2006-01-02")]
		var daySlots []AvailabilitySlotOption
		for _, column := range w.columns {
			if !column.WorksOnDay(day.Weekday()) {
				continue
			}
			columnSchedule, ok := read.Columns[column.ID]
			if !ok || !columnSchedule.Complete() {
				result.unavailableDataChecks++
				continue
			}

			displayName := w.office.Columns[column.ID].DisplayName
			for _, slot := range column.Slots(day) {
				decision := w.policy.Slot(column.ID, slot, columnSchedule)
				if !decision.Bookable {
					continue
				}
				daySlots = append(daySlots, AvailabilitySlotOption{
					Provider:          displayName,
					Time:              formatSlotTime(slot.Start),
					DateTime:          domain.FormatSlotDateTime(slot.Start),
					ColumnID:          column.ID,
					ProfileID:         column.ProfileID,
					Duration:          column.Interval,
					SameStartBooked:   decision.Booked,
					SameStartCapacity: decision.Capacity,
					RequiresForce:     decision.RequiresForce,
				})
			}
		}
		sortAvailabilitySlots(daySlots)
		result.slots = append(result.slots, daySlots...)
	}
	return result
}

func insuranceNotClearedResponse(requestedDate string, decision insurance.InsuranceDecision) AvailabilityResponse {
	return AvailabilityResponse{
		Status:            AvailabilityStatusSuccess,
		Outcome:           AvailabilityOutcomeInsuranceNotCleared,
		RequestedDate:     requestedDate,
		NextAction:        AvailabilityNextActionStaffHelp,
		Message:           decision.Answer,
		Slots:             []AvailabilitySlotOption{},
		InsuranceDecision: &decision,
	}
}

func columnsForProviders(office *domain.OfficeConfig, columns []domain.SchedulerColumn, providers []string) []domain.SchedulerColumn {
	kept := make([]domain.SchedulerColumn, 0, len(columns))
	for _, column := range columns {
		if slices.Contains(providers, office.Columns[column.ID].BillingShortName) {
			kept = append(kept, column)
		}
	}
	return kept
}

func columnsForDoctor(office *domain.OfficeConfig, columns []domain.SchedulerColumn, doctorKey string) []domain.SchedulerColumn {
	kept := make([]domain.SchedulerColumn, 0, len(columns))
	for _, column := range columns {
		if office.Columns[column.ID].ProviderKey == doctorKey {
			kept = append(kept, column)
		}
	}
	return kept
}

func columnsForAppointmentType(office *domain.OfficeConfig, columns []domain.SchedulerColumn, typeID int) []domain.SchedulerColumn {
	kept := make([]domain.SchedulerColumn, 0, len(columns))
	for _, column := range columns {
		if office.Columns[column.ID].AllowsAppointmentType(typeID) {
			kept = append(kept, column)
		}
	}
	return kept
}

const (
	moveUnconfirmedMessage    = "This appointment's doctor or visit type could not be confirmed, so openings cannot be searched for this move. Offer to have office staff move it."
	moveTypeNotAllowedMessage = "This office cannot take this patient's existing appointment type, so openings cannot be searched here for this move. Offer to have office staff move it."
)

func moveNeedsStaffResponse(requestedDate, message string) AvailabilityResponse {
	return AvailabilityResponse{
		Status:        AvailabilityStatusSuccess,
		Outcome:       AvailabilityOutcomeMoveNeedsStaff,
		RequestedDate: requestedDate,
		NextAction:    AvailabilityNextActionStaffHelp,
		Message:       message,
		Slots:         []AvailabilitySlotOption{},
	}
}

func noneResponse(requestedDate, searchStartDate, searchEndDate string) AvailabilityResponse {
	return AvailabilityResponse{
		Status:                AvailabilityStatusSuccess,
		Outcome:               AvailabilityOutcomeNoAvailability,
		AvailabilityFound:     false,
		RequestedDate:         requestedDate,
		ShouldRetrySameSearch: false,
		NextAction:            AvailabilityNextActionAskDifferentPreferences,
		SearchedFrom:          searchStartDate,
		SearchedThrough:       searchEndDate,
		Message: fmt.Sprintf(
			"No availability was found from %s through %s. Do not search this same window again unless the patient changes date, provider, office, or appointment type.",
			searchStartDate,
			searchEndDate,
		),
		Slots: []AvailabilitySlotOption{},
	}
}

func incompleteResponse(
	requestedDate,
	searchStartDate,
	searchEndDate string,
	unavailableDataChecks int,
) AvailabilityResponse {
	return AvailabilityResponse{
		Status:                AvailabilityStatusError,
		Outcome:               AvailabilityOutcomeSearchIncomplete,
		AvailabilityFound:     false,
		RequestedDate:         requestedDate,
		ShouldRetrySameSearch: true,
		NextAction:            AvailabilityNextActionRetryOnceThenAskPreferences,
		SearchedFrom:          searchStartDate,
		SearchedThrough:       searchEndDate,
		Message: fmt.Sprintf(
			"Availability could not be fully checked from %s through %s because appointment data was unavailable for %d provider-date checks. Retry once; if it still cannot be checked, contact office staff.",
			searchStartDate,
			searchEndDate,
			unavailableDataChecks,
		),
		Slots: []AvailabilitySlotOption{},
	}
}

var _ Scheduling = (*service)(nil)
