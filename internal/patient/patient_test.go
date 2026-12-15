package patient_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"slices"
	"strings"
	"testing"
	"time"

	"advancedmd-token-management/internal/advancedmd"
	"advancedmd-token-management/internal/advancedmd/advancedmdtest"
	"advancedmd-token-management/internal/domain"
	"advancedmd-token-management/internal/patient"
	"advancedmd-token-management/internal/safeerrors"
	"advancedmd-token-management/internal/scheduling"
)

const writableMedicalPlan = "Meritain Health"
const writableMedicalCarrier = "car301578"

func TestResolveReturnsCompletePatientForPhoneLookup(t *testing.T) {
	office, ok := domain.LookupOffice("Spring Hill")
	if !ok {
		t.Fatal("Spring Hill office is not configured")
	}

	search := domain.PatientSearch{Phone: "9542872010"}
	amd := advancedmdtest.NewAdapter()
	amd.PatientSearches[search] = []domain.Patient{{
		ID:       "123",
		FullName: "DOE,JANE",
		DOB:      "01/15/1980",
		Phone:    "850-373-3869",
	}}
	amd.Demographics["123"] = domain.PatientDemographics{InsuranceStateKnown: true,
		CarrierName:   "HUMANA MEDICARE",
		CarrierID:     "car40906",
		InsPlanID:     "ins789",
		RespPartyID:   "resp456",
		InsuranceNote: "Humana  Gold Plus HMO\n member H12345678, DOB 01/15/1980",
		DOB:           "01/15/1980",
	}
	amd.AppointmentResults["123"] = advancedmdtest.AppointmentResult{
		Read: advancedmd.AppointmentRead{
			Appointments: []domain.PatientAppointment{{
				ID:                9570263,
				Start:             time.Date(2026, time.March, 18, 12, 0, 0, 0, time.UTC),
				Provider:          "Dr. Austin Bach",
				Type:              "Established Adult Medical (Follow Up)",
				AppointmentTypeID: 1007,
				Facility:          "Abita Eye Group Spring Hill",
				OfficeID:          "spring_hill",
				Office:            "Spring Hill",
			}},
			Complete: true,
		},
	}

	resolver := patient.New(amd, testAppointmentTokens, testNow)
	got, err := resolver.Resolve(context.Background(), patient.ResolveQuery{
		Phone:    "9542872010",
		OfficeID: office.ID,
	})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}

	want := patient.ResolveResult{
		Status:             patient.StatusVerified,
		PatientID:          "123",
		Name:               "DOE,JANE",
		DOB:                "01/15/1980",
		Phone:              "850-373-3869",
		InsuranceCarrier:   "HUMANA MEDICARE",
		InsuranceCarrierID: "car40906",
		InsuranceNote:      "Humana Gold Plus HMO member H####, DOB 01/15/####",
		AppointmentsStatus: patient.AppointmentsFound,
		Appointments: []patient.Appointment{{
			ID:        9570263,
			Date:      "Wednesday, March 18, 2026",
			Time:      "12:00 PM",
			Provider:  "Dr. Austin Bach",
			Type:      "Established Adult Medical (Follow Up)",
			VisitType: "medical",
			Facility:  "Abita Eye Group Spring Hill",
			OfficeID:  "spring_hill",
			Office:    "Spring Hill",
		}},
		Message: "Patient verified with 1 appointment(s)",
	}
	assertResolveResult(t, got, want)

	var _ advancedmd.PatientRecords = amd
}

func TestCreateOwnsValidationAndOfficeResolution(t *testing.T) {
	amd := advancedmdtest.NewAdapter()

	command := validCreateCommand()
	command.Office = "Unknown"
	command.FirstName = ""
	got := patient.New(amd, testAppointmentTokens, testNow).Create(context.Background(), command)

	if got.Status != patient.CreateStatusError || got.Outcome != patient.MutationValidationFailed {
		t.Fatalf("Create() = %+v, want validation failure", got)
	}
	if got.Message != `unknown office: "Unknown". Valid options: Crystal River, Hollywood, North Miami Beach Optical, Spring Hill, Sweetwater` {
		t.Fatalf("Message = %q", got.Message)
	}
	if amd.CreatePatientCalls != 0 {
		t.Fatalf("CreatePatient calls = %d, want none", amd.CreatePatientCalls)
	}
}

func TestCreateRejectsInvalidDOBBeforeAnyAdvancedMDCall(t *testing.T) {
	for _, dob := range []string{"13/45/2020", ""} {
		t.Run(dob, func(t *testing.T) {
			amd := advancedmdtest.NewAdapter()
			command := validCreateCommand()
			command.DOB = dob

			got := patient.New(amd, testAppointmentTokens, testNow).Create(context.Background(), command)

			if got.Status != patient.CreateStatusError || got.Outcome != patient.MutationValidationFailed || got.Message == "" {
				t.Fatalf("Create(dob=%q) = %+v, want validation failure", dob, got)
			}
			if amd.SearchPatientCalls != 0 || amd.CreatePatientCalls != 0 || amd.AddInsuranceCalls != 0 {
				t.Fatalf("Create(dob=%q) called AdvancedMD: searches=%d creates=%d insurance=%d", dob, amd.SearchPatientCalls, amd.CreatePatientCalls, amd.AddInsuranceCalls)
			}
		})
	}
}

func TestCreateAcceptsTheDOBFormatsAbitaSends(t *testing.T) {
	for _, dob := range []string{"1/5/1980", "01/05/1980", "1/15/1980", "01/5/1980"} {
		t.Run(dob, func(t *testing.T) {
			amd := advancedmdtest.NewAdapter()
			command := validCreateCommand()
			command.DOB = dob

			got := patient.New(amd, testAppointmentTokens, testNow).Create(context.Background(), command)

			if got.Status != patient.CreateStatusCreated || amd.CreatePatientCalls != 1 {
				t.Fatalf("Create(dob=%q) = %+v with %d writes, want one created patient", dob, got, amd.CreatePatientCalls)
			}
		})
	}
}

func TestCreateReturnsStableRejectionWithoutRetry(t *testing.T) {
	amd := advancedmdtest.NewAdapter()
	amd.CreatePatientError = advancedmd.NewError(safeerrors.CategoryRejected)

	got := patient.New(amd, testAppointmentTokens, testNow).Create(context.Background(), validCreateCommand())

	if got.Status != patient.CreateStatusError || got.Outcome != patient.MutationRejected {
		t.Fatalf("Create() = %+v, want stable rejection", got)
	}
	if amd.CreatePatientCalls != 1 {
		t.Fatalf("CreatePatient calls = %d, want one", amd.CreatePatientCalls)
	}
	if amd.SearchPatientCalls != 1 {
		t.Fatalf("SearchPatients calls = %d, want one pre-write baseline read", amd.SearchPatientCalls)
	}
}

func TestCreateReconcilesAmbiguousWriteAfterTransientReadFailure(t *testing.T) {
	search := domain.PatientSearch{Phone: "9542872010"}
	amd := advancedmdtest.NewAdapter()
	amd.CreatePatientError = advancedmd.NewAmbiguousWriteError(safeerrors.CategoryUnavailable)
	amd.PatientSearchSequence[search] = []advancedmdtest.PatientSearchStep{
		{},
		{Err: advancedmd.NewError(safeerrors.CategoryNetwork)},
		{Patients: []domain.Patient{{
			ID:       "123",
			FullName: "DOE,JANE",
			DOB:      "01/15/1980",
			Phone:    "(954)287-2010",
		}}},
	}
	amd.Demographics["123"] = domain.PatientDemographics{InsuranceStateKnown: true, RespPartyID: "resp456"}

	got := patient.New(amd, testAppointmentTokens, testNow).Create(context.Background(), validCreateCommand())

	if got.Status != patient.CreateStatusCreated || got.Outcome != patient.MutationReconciledSuccess {
		t.Fatalf("Create() = %+v, want reconciled success", got)
	}
	if amd.CreatePatientCalls != 1 {
		t.Fatalf("CreatePatient calls = %d, want one", amd.CreatePatientCalls)
	}
	if amd.SearchPatientCalls != 3 {
		t.Fatalf("SearchPatients calls = %d, want baseline plus transient read and retry", amd.SearchPatientCalls)
	}
	if amd.AddInsuranceCalls != 1 {
		t.Fatalf("AddPatientInsurance calls = %d, want one after reconciliation", amd.AddInsuranceCalls)
	}
}

func TestCreateKeepsEmptyReconciliationLookupIndeterminate(t *testing.T) {
	amd := advancedmdtest.NewAdapter()
	amd.CreatePatientError = advancedmd.NewAmbiguousWriteError(safeerrors.CategoryUnavailable)

	got := patient.New(amd, testAppointmentTokens, testNow).Create(context.Background(), validCreateCommand())

	if got.Status != patient.CreateStatusError || got.Outcome != patient.MutationIndeterminateWrite {
		t.Fatalf("Create() = %+v, want indeterminate write", got)
	}
	if amd.CreatePatientCalls != 1 || amd.AddInsuranceCalls != 0 {
		t.Fatalf("mutation calls = create:%d insurance:%d, want 1/0", amd.CreatePatientCalls, amd.AddInsuranceCalls)
	}
	if amd.SearchPatientCalls != 4 {
		t.Fatalf("SearchPatients calls = %d, want baseline plus three bounded polls", amd.SearchPatientCalls)
	}
	if !strings.Contains(got.Message, "Do not retry automatically") {
		t.Fatalf("Message = %q, want no-retry guidance", got.Message)
	}
}

func TestCreatePollsUntilNewPatientBecomesVisible(t *testing.T) {
	search := domain.PatientSearch{Phone: "9542872010"}
	amd := advancedmdtest.NewAdapter()
	amd.CreatePatientError = advancedmd.NewAmbiguousWriteError(safeerrors.CategoryUnavailable)
	amd.PatientSearchSequence[search] = []advancedmdtest.PatientSearchStep{
		{},
		{},
		{Patients: []domain.Patient{{
			ID:       "123",
			FullName: "DOE,JANE",
			DOB:      "01/15/1980",
			Phone:    "(954)287-2010",
		}}},
	}
	amd.Demographics["123"] = domain.PatientDemographics{InsuranceStateKnown: true, RespPartyID: "resp456"}

	got := patient.New(amd, testAppointmentTokens, testNow).Create(context.Background(), validCreateCommand())

	if got.Status != patient.CreateStatusCreated || got.Outcome != patient.MutationReconciledSuccess {
		t.Fatalf("Create() = %+v, want reconciled success after visibility delay", got)
	}
	if amd.SearchPatientCalls != 3 {
		t.Fatalf("SearchPatients calls = %d, want baseline plus two post-write polls", amd.SearchPatientCalls)
	}
	if amd.AddInsuranceCalls != 1 {
		t.Fatalf("AddPatientInsurance calls = %d, want one", amd.AddInsuranceCalls)
	}
}

func TestCreateKeepsUnidentifiablePostWriteMatchIndeterminate(t *testing.T) {
	search := domain.PatientSearch{Phone: "9542872010"}
	amd := advancedmdtest.NewAdapter()
	amd.CreatePatientError = advancedmd.NewAmbiguousWriteError(safeerrors.CategoryUnavailable)
	amd.PatientSearchSequence[search] = []advancedmdtest.PatientSearchStep{
		{},
		{Patients: []domain.Patient{
			{
				ID:       "123",
				FullName: "DOE,JANE",
				DOB:      "01/15/1980",
				Phone:    "(954)287-2010",
			},
			{
				FullName: "DOE,JANE",
				DOB:      "01/15/1980",
				Phone:    "(954)287-2010",
			},
		}},
	}
	amd.Demographics["123"] = domain.PatientDemographics{InsuranceStateKnown: true, RespPartyID: "resp456"}

	got := patient.New(amd, testAppointmentTokens, testNow).Create(context.Background(), validCreateCommand())

	if got.Status != patient.CreateStatusError || got.Outcome != patient.MutationIndeterminateWrite {
		t.Fatalf("Create() = %+v, want unidentifiable post-write match to remain indeterminate", got)
	}
	if amd.CreatePatientCalls != 1 || amd.AddInsuranceCalls != 0 {
		t.Fatalf("mutation calls = create:%d insurance:%d, want 1/0", amd.CreatePatientCalls, amd.AddInsuranceCalls)
	}
	if amd.SearchPatientCalls != 2 {
		t.Fatalf("SearchPatients calls = %d, want baseline plus one unsafe result", amd.SearchPatientCalls)
	}
}

func TestCreateRefusesExistingPatientOnCallerPhone(t *testing.T) {
	search := domain.PatientSearch{Phone: "9542872010"}
	amd := advancedmdtest.NewAdapter()
	amd.PatientSearches[search] = []domain.Patient{{
		ID:       "123",
		FullName: "DOE-SMITH,JANE A",
		DOB:      "1/15/1980",
		Phone:    "(954)287-2010",
	}}

	got := patient.New(amd, testAppointmentTokens, testNow).Create(context.Background(), validCreateCommand())

	if got.Status != patient.CreateStatusError || got.Outcome != patient.MutationValidationFailed {
		t.Fatalf("Create() = %+v, want existing-patient validation failure", got)
	}
	if !strings.Contains(got.Message, "look up the existing patient") {
		t.Fatalf("Message = %q, want existing-patient guidance", got.Message)
	}
	if amd.CreatePatientCalls != 0 || amd.SearchPatientCalls != 1 {
		t.Fatalf("calls = create:%d search:%d, want 0/1", amd.CreatePatientCalls, amd.SearchPatientCalls)
	}
}

func TestCreateAllowsHouseholdMemberOnCallerPhone(t *testing.T) {
	search := domain.PatientSearch{Phone: "9542872010"}
	amd := advancedmdtest.NewAdapter()
	amd.PatientSearches[search] = []domain.Patient{{
		ID:       "123",
		FullName: "DOE,JOHN",
		DOB:      "01/15/1980",
		Phone:    "(954)287-2010",
	}}

	got := patient.New(amd, testAppointmentTokens, testNow).Create(context.Background(), validCreateCommand())

	if got.Status != patient.CreateStatusCreated || amd.CreatePatientCalls != 1 {
		t.Fatalf("Create() = %+v with %d writes, want one created patient", got, amd.CreatePatientCalls)
	}
}

func TestCreateDoesNotAdoptPreexistingPatientWhoseLookupDetailsChanged(t *testing.T) {
	search := domain.PatientSearch{Phone: "9542872010"}
	existing := domain.Patient{
		ID:       "123",
		FullName: "DOE,JANE",
		DOB:      "01/15/1980",
		Phone:    "(954)287-2010",
	}
	amd := advancedmdtest.NewAdapter()
	amd.CreatePatientError = advancedmd.NewAmbiguousWriteError(safeerrors.CategoryUnavailable)
	amd.PatientSearchSequence[search] = []advancedmdtest.PatientSearchStep{{
		Patients: []domain.Patient{{
			ID: "123",
		}},
	}}
	amd.PatientSearches[search] = []domain.Patient{existing}
	amd.Demographics["123"] = domain.PatientDemographics{InsuranceStateKnown: true, RespPartyID: "resp456"}

	got := patient.New(amd, testAppointmentTokens, testNow).Create(context.Background(), validCreateCommand())

	if got.Status != patient.CreateStatusError || got.Outcome != patient.MutationIndeterminateWrite {
		t.Fatalf("Create() = %+v, want changed pre-existing match to remain indeterminate", got)
	}
	if amd.CreatePatientCalls != 1 || amd.AddInsuranceCalls != 0 {
		t.Fatalf("mutation calls = create:%d insurance:%d, want 1/0", amd.CreatePatientCalls, amd.AddInsuranceCalls)
	}
	if amd.SearchPatientCalls != 4 {
		t.Fatalf("SearchPatients calls = %d, want baseline plus three bounded polls", amd.SearchPatientCalls)
	}
}

func TestCreateDoesNotWriteWithAnUnidentifiableBaselinePatient(t *testing.T) {
	search := domain.PatientSearch{Phone: "9542872010"}
	amd := advancedmdtest.NewAdapter()
	amd.CreatedPatient = domain.CreatedPatient{
		ID:          "123",
		RespPartyID: "resp456",
		Name:        "DOE,JANE",
	}
	amd.PatientSearches[search] = []domain.Patient{{
		FullName: "DOE,JANE",
		DOB:      "01/15/1980",
		Phone:    "(954)287-2010",
	}}

	got := patient.New(amd, testAppointmentTokens, testNow).Create(context.Background(), validCreateCommand())

	if got.Status != patient.CreateStatusError || got.Outcome != patient.MutationFailed {
		t.Fatalf("Create() = %+v, want safe pre-write failure", got)
	}
	if amd.CreatePatientCalls != 0 || amd.AddInsuranceCalls != 0 {
		t.Fatalf("mutation calls = create:%d insurance:%d, want 0/0", amd.CreatePatientCalls, amd.AddInsuranceCalls)
	}
	if amd.SearchPatientCalls != 1 {
		t.Fatalf("SearchPatients calls = %d, want one baseline read", amd.SearchPatientCalls)
	}
}

func TestCreateDoesNotWriteWithoutAReconciliationBaseline(t *testing.T) {
	search := domain.PatientSearch{Phone: "9542872010"}
	amd := advancedmdtest.NewAdapter()
	amd.PatientErrors[search] = advancedmd.NewError(safeerrors.CategoryNetwork)

	got := patient.New(amd, testAppointmentTokens, testNow).Create(context.Background(), validCreateCommand())

	if got.Status != patient.CreateStatusError || got.Outcome != patient.MutationFailed {
		t.Fatalf("Create() = %+v, want safe pre-write failure", got)
	}
	if amd.CreatePatientCalls != 0 || amd.AddInsuranceCalls != 0 {
		t.Fatalf("mutation calls = create:%d insurance:%d, want 0/0", amd.CreatePatientCalls, amd.AddInsuranceCalls)
	}
	if amd.SearchPatientCalls != 3 {
		t.Fatalf("SearchPatients calls = %d, want bounded baseline retries", amd.SearchPatientCalls)
	}
}

func TestCreateReturnsIndeterminateWhenReconciliationCannotProveOutcome(t *testing.T) {
	search := domain.PatientSearch{Phone: "9542872010"}
	amd := advancedmdtest.NewAdapter()
	amd.CreatePatientError = advancedmd.NewAmbiguousWriteError(safeerrors.CategoryUnavailable)
	amd.PatientSearchSequence[search] = []advancedmdtest.PatientSearchStep{
		{},
		{Err: advancedmd.NewError(safeerrors.CategoryNetwork)},
		{Err: advancedmd.NewError(safeerrors.CategoryNetwork)},
		{Err: advancedmd.NewError(safeerrors.CategoryNetwork)},
	}

	got := patient.New(amd, testAppointmentTokens, testNow).Create(context.Background(), validCreateCommand())

	if got.Status != patient.CreateStatusError || got.Outcome != patient.MutationIndeterminateWrite {
		t.Fatalf("Create() = %+v, want indeterminate write", got)
	}
	if amd.CreatePatientCalls != 1 || amd.AddInsuranceCalls != 0 {
		t.Fatalf("mutation calls = create:%d insurance:%d, want 1/0", amd.CreatePatientCalls, amd.AddInsuranceCalls)
	}
	if amd.SearchPatientCalls != 4 {
		t.Fatalf("SearchPatients calls = %d, want baseline plus bounded three attempts", amd.SearchPatientCalls)
	}
}

func TestCreateReconcilesAmbiguousInsuranceAttachment(t *testing.T) {
	amd := advancedmdtest.NewAdapter()
	amd.CreatedPatient = domain.CreatedPatient{
		ID:          "123",
		RespPartyID: "resp456",
		Name:        "DOE,JANE",
	}
	amd.AddInsuranceError = advancedmd.NewAmbiguousWriteError(safeerrors.CategoryUnavailable)
	amd.Demographics["123"] = domain.PatientDemographics{
		CarrierName:         writableMedicalPlan,
		CarrierID:           writableMedicalCarrier,
		InsPlanID:           "ins456",
		RespPartyID:         "resp456",
		SubscriberNum:       "H123",
		InsuranceStateKnown: true,
	}

	got := patient.New(amd, testAppointmentTokens, testNow).Create(context.Background(), validCreateCommand())

	if got.Status != patient.CreateStatusCreated || got.Outcome != patient.MutationReconciledSuccess {
		t.Fatalf("Create() = %+v, want reconciled insurance success", got)
	}
	if amd.AddInsuranceCalls != 1 || amd.DemographicCalls != 1 {
		t.Fatalf("calls = add:%d demographics:%d, want 1/1", amd.AddInsuranceCalls, amd.DemographicCalls)
	}
}

func TestResolveReturnsLightweightCandidatesWithoutHydrationForMultipleMatches(t *testing.T) {
	office, _ := domain.LookupOffice("Spring Hill")

	search := domain.PatientSearch{Phone: "5552223333"}
	amd := advancedmdtest.NewAdapter()
	amd.PatientSearches[search] = []domain.Patient{
		{ID: "123", FullName: "DOE,JANE", DOB: "01/15/1980", Phone: "5552223333"},
		{ID: "456", FullName: "DOE,JOHN", DOB: "03/20/1982", Phone: "5552223333"},
	}
	got, err := patient.New(amd, testAppointmentTokens, testNow).Resolve(context.Background(), patient.ResolveQuery{
		Phone:    "5552223333",
		OfficeID: office.ID,
	})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}

	if got.Status != patient.StatusMultipleMatches {
		t.Fatalf("Status = %q, want %q", got.Status, patient.StatusMultipleMatches)
	}
	if got.Message != "Found 2 patients for this phone number. Ask the caller to confirm their name." {
		t.Fatalf("Message = %q", got.Message)
	}
	if got.Appointments == nil || len(got.Appointments) != 0 {
		t.Fatalf("top-level Appointments = %#v, want non-nil empty slice", got.Appointments)
	}
	if len(got.Matches) != 2 {
		t.Fatalf("Matches = %+v, want two candidates", got.Matches)
	}
	if got.Matches[0].Status != "candidate" ||
		got.Matches[0].PatientID != "123" ||
		got.Matches[0].FirstName != "JANE" ||
		got.Matches[0].LastName != "DOE" ||
		got.Matches[0].DOB != "01/15/1980" {
		t.Fatalf("first match = %+v", got.Matches[0])
	}
	if got.Matches[1].Status != "candidate" ||
		got.Matches[1].PatientID != "456" ||
		got.Matches[1].FirstName != "JOHN" ||
		got.Matches[1].LastName != "DOE" ||
		got.Matches[1].DOB != "03/20/1982" {
		t.Fatalf("second match = %+v", got.Matches[1])
	}
	if amd.DemographicCalls != 0 || amd.AppointmentReadCalls != 0 {
		t.Fatalf(
			"hydration calls = demographics:%d appointments:%d, want 0/0",
			amd.DemographicCalls,
			amd.AppointmentReadCalls,
		)
	}
}

func TestResolveDoesNotHydrateAmbiguousFirstNameCandidates(t *testing.T) {
	office, _ := domain.LookupOffice("Spring Hill")
	search := domain.PatientSearch{Phone: "5552223333"}
	amd := advancedmdtest.NewAdapter()
	amd.PatientSearches[search] = []domain.Patient{
		{ID: "123", FullName: "DOE,JANE", DOB: "01/15/1980"},
		{ID: "456", FullName: "DOE,JANET", DOB: "03/20/1982"},
	}

	got, err := patient.New(amd, testAppointmentTokens, testNow).Resolve(context.Background(), patient.ResolveQuery{
		Phone:     "5552223333",
		FirstName: "Ja",
		OfficeID:  office.ID,
	})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if got.Status != patient.StatusMultipleMatches || len(got.Matches) != 2 {
		t.Fatalf("Resolve() = %+v, want two ambiguous candidates", got)
	}
	if amd.DemographicCalls != 0 || amd.AppointmentReadCalls != 0 {
		t.Fatalf(
			"hydration calls = demographics:%d appointments:%d, want 0/0",
			amd.DemographicCalls,
			amd.AppointmentReadCalls,
		)
	}
}

func TestResolvePreservesMalformedAndTimeoutSearchErrors(t *testing.T) {
	office, _ := domain.LookupOffice("Spring Hill")
	search := domain.PatientSearch{Phone: "9542872010"}
	tests := []struct {
		name     string
		category safeerrors.Category
	}{
		{name: "malformed provider response", category: safeerrors.CategoryInvalidResponse},
		{name: "provider timeout", category: safeerrors.CategoryTimeout},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			amd := advancedmdtest.NewAdapter()
			amd.PatientErrors[search] = advancedmd.NewError(test.category)

			got, err := patient.New(amd, testAppointmentTokens, testNow).Resolve(context.Background(), patient.ResolveQuery{
				Phone:    "9542872010",
				OfficeID: office.ID,
			})
			if err == nil || advancedmd.CategoryOf(err) != test.category {
				t.Fatalf("Resolve() error = %v, want category %q", err, test.category)
			}
			if got.Status != "" || got.Observation.CandidateCountBucket != "unknown" {
				t.Fatalf("Resolve() = %+v, want unresolved compatible error", got)
			}
			if amd.DemographicCalls != 0 || amd.AppointmentReadCalls != 0 {
				t.Fatalf(
					"hydration calls = demographics:%d appointments:%d, want 0/0",
					amd.DemographicCalls,
					amd.AppointmentReadCalls,
				)
			}
		})
	}
}

func validCreateCommand() patient.CreateCommand {
	return patient.CreateCommand{
		FirstName:       "Jane",
		LastName:        "Doe",
		DOB:             "01/15/1980",
		Phone:           "9542872010",
		Street:          "123 Main St",
		City:            "Spring Hill",
		State:           "FL",
		Zip:             "34609",
		Sex:             "female",
		InsurancePlanID: "meritain-health",
		SubscriberName:  "Jane Doe",
		SubscriberNum:   "H123",
		Office:          "Spring Hill",
	}
}

func validUpdateInsuranceCommand() patient.UpdateInsuranceCommand {
	return patient.UpdateInsuranceCommand{
		PatientID:       "123",
		DOB:             "01/15/1980",
		InsurancePlanID: "meritain-health",
		SubscriberName:  "Jane Doe",
		SubscriberNum:   "H123",
		Office:          "Spring Hill",
	}
}

func TestResolveSelectsPatientByVerifiedDemographics(t *testing.T) {
	office, _ := domain.LookupOffice("Hollywood")
	candidates := []domain.Patient{
		{ID: "123", FullName: "DOE,JANE", DOB: "01/15/1980"},
		{ID: "456", FullName: "DOE,JANET", DOB: "03/20/1982"},
	}

	tests := []struct {
		name    string
		command patient.ResolveCommand
		search  domain.PatientSearch
		wantID  string
	}{
		{
			name:    "phone and first name",
			command: patient.ResolveCommand{Phone: "555-222-3333", FirstName: "Janet"},
			search:  domain.PatientSearch{Phone: "5552223333"},
			wantID:  "456",
		},
		{
			name:    "phone and DOB",
			command: patient.ResolveCommand{Phone: "555-222-3333", DOB: "1/15/1980"},
			search:  domain.PatientSearch{Phone: "5552223333"},
			wantID:  "123",
		},
		{
			name:    "phone first name and DOB",
			command: patient.ResolveCommand{Phone: "555-222-3333", FirstName: "Jane", DOB: "01-15-1980"},
			search:  domain.PatientSearch{Phone: "5552223333"},
			wantID:  "123",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			amd := advancedmdtest.NewAdapter()
			amd.PatientSearches[test.search] = candidates
			amd.Demographics["123"] = domain.PatientDemographics{InsuranceStateKnown: true}
			amd.Demographics["456"] = domain.PatientDemographics{InsuranceStateKnown: true}

			query, message := test.command.Parse(office.ID, testNow())
			if message != "" {
				t.Fatalf("Parse() = %q", message)
			}
			got, err := patient.New(amd, testAppointmentTokens, testNow).Resolve(context.Background(), query)
			if err != nil {
				t.Fatalf("Resolve() error = %v", err)
			}
			if got.Status != patient.StatusVerified || got.PatientID != test.wantID {
				t.Fatalf("Resolve() = %+v, want verified patient %s", got, test.wantID)
			}
		})
	}
}

func TestResolveReturnsNoMatchWithoutHydratingPatientData(t *testing.T) {
	office, _ := domain.LookupOffice("Spring Hill")
	amd := advancedmdtest.NewAdapter()

	got, err := patient.New(amd, testAppointmentTokens, testNow).Resolve(context.Background(), patient.ResolveQuery{
		Phone:    "9542872010",
		OfficeID: office.ID,
	})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if got.Status != patient.StatusNotFound {
		t.Fatalf("Status = %q, want not_found", got.Status)
	}
	if got.Message != "No patient found for that phone number" {
		t.Fatalf("Message = %q", got.Message)
	}
	if got.Appointments == nil || len(got.Appointments) != 0 {
		t.Fatalf("Appointments = %#v, want non-nil empty slice", got.Appointments)
	}
}

func TestResolveRefreshesKnownPatientByID(t *testing.T) {
	office, _ := domain.LookupOffice("Spring Hill")
	amd := advancedmdtest.NewAdapter()
	amd.Demographics["123"] = domain.PatientDemographics{InsuranceStateKnown: true,
		FullName:    "DOE,JANE",
		CarrierName: "HUMANA MEDICARE",
		CarrierID:   "car40906",
		DOB:         "01/15/1980",
	}
	amd.AppointmentResults["123"] = advancedmdtest.AppointmentResult{
		Read: advancedmd.AppointmentRead{
			Appointments: []domain.PatientAppointment{{
				ID:       9570263,
				Start:    time.Date(2026, time.March, 18, 12, 0, 0, 0, time.UTC),
				OfficeID: "spring_hill",
				Office:   "Spring Hill",
			}},
			Complete: true,
		},
	}

	got, err := patient.New(amd, testAppointmentTokens, testNow).Resolve(context.Background(), patient.ResolveQuery{
		PatientID: "123",
		OfficeID:  office.ID,
	})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if got.Status != patient.StatusVerified || got.PatientID != "123" {
		t.Fatalf("Resolve() = %+v, want verified patient 123", got)
	}
	if got.Name != "DOE,JANE" {
		t.Fatalf("Name = %q, want DOE,JANE", got.Name)
	}
	if got.DOB != "01/15/1980" || got.InsuranceDecision == nil || !got.InsuranceDecision.CanSchedule {
		t.Fatalf("demographics = %+v", got)
	}
	if got.AppointmentsStatus != patient.AppointmentsFound || len(got.Appointments) != 1 {
		t.Fatalf("appointments = %q %+v", got.AppointmentsStatus, got.Appointments)
	}
	if amd.SearchPatientCalls != 0 || amd.DemographicCalls != 1 || amd.AppointmentReadCalls != 1 {
		t.Fatalf(
			"provider calls = search:%d demographics:%d appointments:%d, want 0/1/1",
			amd.SearchPatientCalls,
			amd.DemographicCalls,
			amd.AppointmentReadCalls,
		)
	}
}

func TestResolveReportsWhetherThePatientHasACompletedVisit(t *testing.T) {
	office, _ := domain.LookupOffice("Spring Hill")
	for name, seen := range map[string]bool{"never seen": false, "seen before": true} {
		t.Run(name, func(t *testing.T) {
			amd := advancedmdtest.NewAdapter()
			amd.Demographics["123"] = domain.PatientDemographics{InsuranceStateKnown: true, FullName: "DOE,JANE", DOB: "01/15/1980"}
			amd.CompletedVisits["123"] = seen

			got, err := patient.New(amd, testAppointmentTokens, testNow).Resolve(context.Background(), patient.ResolveQuery{
				PatientID: "123",
				OfficeID:  office.ID,
			})
			if err != nil || got.Status != patient.StatusVerified {
				t.Fatalf("Resolve() = %+v, %v; want a verified patient", got, err)
			}
			if got.HasCompletedVisit == nil || *got.HasCompletedVisit != seen {
				t.Fatalf("HasCompletedVisit = %v, want %t", got.HasCompletedVisit, seen)
			}
			wire, err := json.Marshal(got)
			if err != nil {
				t.Fatal(err)
			}
			if want := fmt.Sprintf(`"hasCompletedVisit":%t`, seen); !strings.Contains(string(wire), want) {
				t.Fatalf("reply = %s, want %s", wire, want)
			}
		})
	}
}

func TestResolveFlagsBadDebtPatient(t *testing.T) {
	office, _ := domain.LookupOffice("Spring Hill")
	for _, badDebt := range []bool{true, false} {
		amd := advancedmdtest.NewAdapter()
		amd.Demographics["123"] = domain.PatientDemographics{InsuranceStateKnown: true,
			FullName: "DOE,JANE",
			DOB:      "01/15/1980",
			BadDebt:  badDebt,
		}
		amd.AppointmentResults["123"] = advancedmdtest.AppointmentResult{
			Read: advancedmd.AppointmentRead{Complete: true},
		}

		got, err := patient.New(amd, testAppointmentTokens, testNow).Resolve(context.Background(), patient.ResolveQuery{
			PatientID: "123",
			OfficeID:  office.ID,
		})
		if err != nil {
			t.Fatalf("Resolve() error = %v", err)
		}
		if got.Status != patient.StatusVerified || got.BadDebt != badDebt {
			t.Fatalf("Resolve() status=%q badDebt=%v, want verified badDebt=%v", got.Status, got.BadDebt, badDebt)
		}
	}
}

func TestResolveStartsDemographicsAndAppointmentsConcurrently(t *testing.T) {
	office, _ := domain.LookupOffice("Spring Hill")
	demographicsStarted := make(chan struct{}, 1)
	appointmentsStarted := make(chan struct{}, 1)
	demographicsRelease := make(chan struct{})
	appointmentsRelease := make(chan struct{})
	amd := advancedmdtest.NewAdapter()
	amd.Demographics["123"] = domain.PatientDemographics{InsuranceStateKnown: true}
	amd.PatientSearches[domain.PatientSearch{Phone: "9542872010"}] = []domain.Patient{{
		ID:       "123",
		FullName: "DOE,JANE",
		DOB:      "01/15/1980",
	}}
	amd.DemographicsStarted = demographicsStarted
	amd.DemographicsRelease = demographicsRelease
	amd.AppointmentsStarted = appointmentsStarted
	amd.AppointmentsRelease = appointmentsRelease

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	type resolveResponse struct {
		result patient.ResolveResult
		err    error
	}
	resolved := make(chan resolveResponse, 1)
	go func() {
		result, err := patient.New(amd, testAppointmentTokens, testNow).Resolve(ctx, patient.ResolveQuery{
			Phone:    "9542872010",
			OfficeID: office.ID,
		})
		resolved <- resolveResponse{result: result, err: err}
	}()

	select {
	case <-demographicsStarted:
	case <-ctx.Done():
		t.Fatal("demographic read did not start")
	}
	select {
	case <-appointmentsStarted:
	case <-ctx.Done():
		t.Fatal("appointment read did not start while demographics was blocked")
	}
	close(demographicsRelease)
	close(appointmentsRelease)

	response := <-resolved
	if response.err != nil {
		t.Fatalf("Resolve() error = %v", response.err)
	}
	if response.result.Status != patient.StatusVerified {
		t.Fatalf("Resolve() = %+v, want verified patient", response.result)
	}
}

func TestResolveKeepsVerifiedPatientWhenAppointmentsFail(t *testing.T) {
	office, _ := domain.LookupOffice("Spring Hill")
	amd := advancedmdtest.NewAdapter()
	amd.Demographics["123"] = domain.PatientDemographics{InsuranceStateKnown: true}
	amd.PatientSearches[domain.PatientSearch{Phone: "9542872010"}] = []domain.Patient{{
		ID: "123", FullName: "DOE,JANE", DOB: "01/15/1980",
	}}
	amd.AppointmentResults["123"] = advancedmdtest.AppointmentResult{
		Err: advancedmd.NewError(safeerrors.CategoryUpstreamStatus),
	}

	var logs bytes.Buffer
	previousWriter := log.Writer()
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(previousWriter) })

	got, err := patient.New(amd, testAppointmentTokens, testNow).Resolve(context.Background(), patient.ResolveQuery{
		Phone:    "9542872010",
		OfficeID: office.ID,
	})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if got.Status != patient.StatusVerified {
		t.Fatalf("Status = %q, want verified", got.Status)
	}
	if got.AppointmentsStatus != patient.AppointmentsError {
		t.Fatalf("AppointmentsStatus = %q, want error", got.AppointmentsStatus)
	}
	if got.HasCompletedVisit != nil {
		t.Fatalf("HasCompletedVisit = %t, want unknown when the visit read failed", *got.HasCompletedVisit)
	}
	if got.ProviderFailure != safeerrors.CategoryUpstreamStatus {
		t.Fatalf("ProviderFailure = %q, want upstream_status", got.ProviderFailure)
	}
	if got.AppointmentsMessage != "Failed to retrieve appointments from AdvancedMD. Please try again." {
		t.Fatalf("AppointmentsMessage = %q", got.AppointmentsMessage)
	}
	if got.Message != "Patient verified, appointment lookup unavailable" {
		t.Fatalf("Message = %q", got.Message)
	}
	if got.Appointments == nil || len(got.Appointments) != 0 {
		t.Fatalf("Appointments = %#v, want non-nil empty slice", got.Appointments)
	}
	for _, forbidden := range []string{"patientId=123", "token=secret", "status 500"} {
		if strings.Contains(logs.String(), forbidden) {
			t.Fatalf("logs exposed %q: %s", forbidden, logs.String())
		}
	}
	if !strings.Contains(logs.String(), "patient-resolve: failed to get appointments category=upstream_status") {
		t.Fatalf("logs = %q, want safe classified failure", logs.String())
	}
}

type stalledAppointmentRecords struct {
	*advancedmdtest.Adapter
	appointmentsAbandoned chan struct{}
}

func (r stalledAppointmentRecords) ReadPatientAppointments(ctx context.Context, _ domain.PatientAppointmentsQuery) (advancedmd.AppointmentRead, error) {
	<-ctx.Done()
	close(r.appointmentsAbandoned)
	return advancedmd.AppointmentRead{}, advancedmd.NewError(safeerrors.Classify(ctx.Err()))
}

func (r stalledAppointmentRecords) GetPatientDemographics(ctx context.Context, patientID string) (domain.PatientDemographics, error) {
	select {
	case <-r.appointmentsAbandoned:
	case <-ctx.Done():
	}
	if err := ctx.Err(); err != nil {
		return domain.PatientDemographics{}, advancedmd.NewError(safeerrors.Classify(err))
	}
	return r.Adapter.GetPatientDemographics(ctx, patientID)
}

func TestResolveReturnsVerifiedPatientBeforeDeadlineWhenAppointmentsStall(t *testing.T) {
	office, _ := domain.LookupOffice("Spring Hill")
	amd := advancedmdtest.NewAdapter()
	amd.Demographics["123"] = domain.PatientDemographics{InsuranceStateKnown: true}
	amd.PatientSearches[domain.PatientSearch{Phone: "9542872010"}] = []domain.Patient{{
		ID: "123", FullName: "DOE,JANE", DOB: "01/15/1980",
	}}
	records := stalledAppointmentRecords{Adapter: amd, appointmentsAbandoned: make(chan struct{})}

	ctx, cancel := context.WithTimeout(context.Background(), 1250*time.Millisecond)
	defer cancel()
	got, err := patient.New(records, testAppointmentTokens, testNow).Resolve(ctx, patient.ResolveQuery{
		Phone:    "9542872010",
		OfficeID: office.ID,
	})
	if ctx.Err() != nil {
		t.Fatalf("Resolve() returned after the request deadline with status %q reason %q", got.Status, got.Reason)
	}
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if got.Status != patient.StatusVerified || got.PatientID != "123" {
		t.Fatalf("Resolve() = %+v, want verified patient 123", got)
	}
	if got.AppointmentsStatus != patient.AppointmentsError || got.ProviderFailure != safeerrors.CategoryTimeout {
		t.Fatalf("appointments = %q failure = %q, want error after appointment timeout", got.AppointmentsStatus, got.ProviderFailure)
	}
}

func TestResolveKnownPatientReturnsUnavailableWhenAdvancedMDCannotAuthenticate(t *testing.T) {
	office, _ := domain.LookupOffice("Spring Hill")
	amd := advancedmdtest.NewAdapter()
	amd.DemographicErrors["123"] = advancedmd.NewError(safeerrors.CategoryUnavailable)

	_, err := patient.New(amd, testAppointmentTokens, testNow).Resolve(context.Background(), patient.ResolveQuery{
		PatientID: "123",
		OfficeID:  office.ID,
	})
	if err == nil {
		t.Fatal("Resolve() error = nil, want unavailable")
	}
	if advancedmd.CategoryOf(err) != safeerrors.CategoryUnavailable {
		t.Fatalf("Resolve() error category = %q", advancedmd.CategoryOf(err))
	}
	if err.Error() != "unavailable" {
		t.Fatalf("Resolve() error = %q, want redacted category", err)
	}
}

func TestResolveDoesNotVerifyPatientWithoutIdentity(t *testing.T) {
	office, _ := domain.LookupOffice("Spring Hill")
	tests := []struct {
		name         string
		demographics domain.PatientDemographics
		err          error
		wantReason   string
		wantFailure  safeerrors.Category
	}{
		{"rejected demographics", domain.PatientDemographics{}, advancedmd.NewError(safeerrors.CategoryRejected), "demographics_failed", safeerrors.CategoryRejected},
		{"authentication failure", domain.PatientDemographics{}, advancedmd.NewError(safeerrors.CategoryAuthentication), "demographics_failed", safeerrors.CategoryAuthentication},
		{"missing name", domain.PatientDemographics{InsuranceStateKnown: true, DOB: "01/15/1980"}, nil, "incomplete_identity", safeerrors.CategoryInvalidResponse},
		{"missing DOB", domain.PatientDemographics{InsuranceStateKnown: true, FullName: "DOE,JANE"}, nil, "incomplete_identity", safeerrors.CategoryInvalidResponse},
		{"unparseable DOB", domain.PatientDemographics{InsuranceStateKnown: true, FullName: "DOE,JANE", DOB: "not a date", CarrierID: "car1"}, nil, "incomplete_identity", safeerrors.CategoryInvalidResponse},
		{"unknown insurance state", domain.PatientDemographics{FullName: "DOE,JANE", DOB: "01/15/1980"}, nil, "insurance_unknown", safeerrors.CategoryInvalidResponse},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			amd := advancedmdtest.NewAdapter()
			amd.Demographics["123"] = test.demographics
			if test.err != nil {
				amd.DemographicErrors["123"] = test.err
			}

			got, err := patient.New(amd, testAppointmentTokens, testNow).Resolve(context.Background(), patient.ResolveQuery{
				PatientID: "123",
				OfficeID:  office.ID,
			})
			if err != nil {
				t.Fatalf("Resolve() error = %v", err)
			}
			if got.Status != patient.StatusUnresolved || got.Reason != test.wantReason || got.ProviderFailure != test.wantFailure {
				t.Fatalf("Resolve() = %+v, want unresolved %s", got, test.wantReason)
			}
			if got.PatientID != "" || got.AppointmentsStatus != "" || len(got.Appointments) != 0 {
				t.Fatalf("Resolve() = %+v, want no patient or appointment claims", got)
			}
		})
	}
}

func TestResolveAppliesPreauthorizationAndPediatricProviderPolicy(t *testing.T) {

	tests := []struct {
		name          string
		officeName    string
		demographics  domain.PatientDemographics
		patientDOB    string
		wantProviders []string
		wantPreauth   bool
		wantAmbiguous bool
	}{
		{
			name:       "Spring Hill accepted carrier",
			officeName: "Spring Hill",
			demographics: domain.PatientDemographics{InsuranceStateKnown: true,
				CarrierName: "UNITED HEALTHCARE AARP",
				CarrierID:   "car302750",
			},
			patientDOB:    "01/01/1980",
			wantProviders: []string{"Dr. Bach", "Dr. Licht", "Dr. Noel"},
			wantPreauth:   false,
			wantAmbiguous: false,
		},
		{
			name:       "Spring Hill carrier with plans that end differently",
			officeName: "Spring Hill",
			demographics: domain.PatientDemographics{InsuranceStateKnown: true,
				CarrierName: "AETNA",
				CarrierID:   "car40887",
			},
			patientDOB:    "01/01/1980",
			wantProviders: []string{},
			wantAmbiguous: true,
		},
		{
			name: "Hollywood referral requirement", officeName: "Hollywood",
			demographics: domain.PatientDemographics{InsuranceStateKnown: true, CarrierName: "CIGNA HMO", CarrierID: "car301345"},
			patientDOB:   "01/01/1980", wantProviders: []string{"Dr. Bach"},
			wantPreauth: true,
		},
		{
			name:       "minor uses pediatric routing",
			officeName: "Spring Hill",
			demographics: domain.PatientDemographics{InsuranceStateKnown: true,
				CarrierName: "UNITED HEALTHCARE AARP",
				CarrierID:   "car302750",
			},
			patientDOB:    "01/01/2015",
			wantProviders: []string{"Dr. Bach"},
			wantPreauth:   false,
			wantAmbiguous: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			office, _ := domain.LookupOffice(test.officeName)
			amd := advancedmdtest.NewAdapter()
			amd.PatientSearches[domain.PatientSearch{Phone: "9542872010"}] = []domain.Patient{{
				ID: "123", FullName: "DOE,JANE", DOB: test.patientDOB,
			}}
			amd.Demographics["123"] = test.demographics

			got, err := patient.New(amd, testAppointmentTokens, testNow).Resolve(context.Background(), patient.ResolveQuery{
				Phone:    "9542872010",
				OfficeID: office.ID,
			})
			if err != nil {
				t.Fatalf("Resolve() error = %v", err)
			}
			decision := got.InsuranceDecision
			if decision == nil || !slices.Equal(decision.AllowedProviders, test.wantProviders) ||
				(len(decision.Requirements) > 0) != test.wantPreauth ||
				(decision.Participation == "unknown") != test.wantAmbiguous {
				t.Fatalf("policy result = %+v", got)
			}
		})
	}
}

func assertResolveResult(t *testing.T, got, want patient.ResolveResult) {
	t.Helper()
	if got.Status != want.Status ||
		got.PatientID != want.PatientID ||
		got.Name != want.Name ||
		got.DOB != want.DOB ||
		got.Phone != want.Phone ||
		got.InsuranceCarrier != want.InsuranceCarrier ||
		got.InsuranceCarrierID != want.InsuranceCarrierID ||
		got.InsuranceNote != want.InsuranceNote ||
		got.AppointmentsStatus != want.AppointmentsStatus ||
		got.AppointmentsMessage != want.AppointmentsMessage ||
		got.Message != want.Message {
		t.Fatalf("Resolve() = %+v, want %+v", got, want)
	}
	if len(got.Appointments) != len(want.Appointments) {
		t.Fatalf("Appointments = %+v, want %+v", got.Appointments, want.Appointments)
	}
	for i := range want.Appointments {
		appointment := got.Appointments[i]
		appointment.CancellationToken, appointment.RescheduleToken = "", ""
		if appointment != want.Appointments[i] {
			t.Fatalf("Appointments = %+v, want %+v", got.Appointments, want.Appointments)
		}
	}
}

var testAppointmentTokens = scheduling.NewAppointmentTokens("test-scheduling-secret", testNow)

func testNow() time.Time {
	return time.Date(2026, time.June, 1, 16, 0, 0, 0, time.UTC)
}

func TestResolveReportsAppointmentsErrorWhenTokensCannotBeIssued(t *testing.T) {
	amd := advancedmdtest.NewAdapter()
	amd.Demographics["123"] = domain.PatientDemographics{InsuranceStateKnown: true, FullName: "DOE,JANE", DOB: "01/15/1980"}
	amd.AppointmentResults["123"] = advancedmdtest.AppointmentResult{
		Read: advancedmd.AppointmentRead{
			Appointments: []domain.PatientAppointment{{
				ID:       9570263,
				Start:    time.Date(2026, time.March, 18, 12, 0, 0, 0, time.UTC),
				OfficeID: "spring_hill",
				Office:   "Spring Hill",
			}},
			Complete: true,
		},
	}
	got, err := patient.New(amd, scheduling.NewAppointmentTokens("", testNow), testNow).Resolve(context.Background(), patient.ResolveQuery{PatientID: "123", OfficeID: "spring_hill"})
	if err != nil || got.AppointmentsStatus != patient.AppointmentsError || len(got.Appointments) != 0 {
		t.Fatalf("Resolve() = %+v, err = %v", got, err)
	}
}

func TestResolveReturnsAppointmentsOutsideConfiguredOfficesWithoutTokens(t *testing.T) {
	amd := advancedmdtest.NewAdapter()
	amd.Demographics["123"] = domain.PatientDemographics{InsuranceStateKnown: true, FullName: "DOE,JANE", DOB: "01/15/1980"}
	amd.AppointmentResults["123"] = advancedmdtest.AppointmentResult{
		Read: advancedmd.AppointmentRead{
			Appointments: []domain.PatientAppointment{{
				ID:       9570268,
				Start:    time.Date(2026, time.June, 20, 8, 30, 0, 0, time.UTC),
				Provider: "Austin Bach",
				Type:     "Adult New Medical Exam",
				Facility: "Abita Eye Group Hollywood",
			}},
			Complete: true,
		},
	}
	got, err := patient.New(amd, testAppointmentTokens, testNow).Resolve(context.Background(), patient.ResolveQuery{PatientID: "123", OfficeID: "spring_hill"})
	if err != nil || got.AppointmentsStatus != patient.AppointmentsFound || len(got.Appointments) != 1 {
		t.Fatalf("Resolve() = %+v, err = %v", got, err)
	}
	want := patient.Appointment{
		ID:       9570268,
		Date:     "Saturday, June 20, 2026",
		Time:     "8:30 AM",
		Provider: "Austin Bach",
		Type:     "Adult New Medical Exam",
		Facility: "Abita Eye Group Hollywood",
	}
	if got.Appointments[0] != want {
		t.Fatalf("appointment = %+v, want %+v without office or tokens", got.Appointments[0], want)
	}
}
