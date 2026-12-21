package patient

import (
	"context"
	"errors"
	"log"
	"strings"
	"time"

	"advancedmd-token-management/internal/advancedmd"
	"advancedmd-token-management/internal/domain"
	"advancedmd-token-management/internal/insurance"
	"advancedmd-token-management/internal/safeerrors"
)

const (
	maxReadAttempts = 3
	readRetryDelay  = 5 * time.Millisecond
)

func retryRead[T any](ctx context.Context, retryable func(error) bool, read func() (T, error)) (T, error) {
	var zero T
	for attempt := 1; attempt <= maxReadAttempts; attempt++ {
		result, err := read()
		if err == nil {
			return result, nil
		}
		if attempt == maxReadAttempts || !retryable(err) {
			return zero, err
		}

		if err := waitReadRetry(ctx, attempt); err != nil {
			return zero, err
		}
	}
	return zero, errors.New("patient read retry exhausted")
}

func waitReadRetry(ctx context.Context, attempt int) error {
	timer := time.NewTimer(readRetryDelay * time.Duration(attempt))
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func isTransientReadError(err error) bool {
	return isTransientPreWriteReadError(err) || advancedmd.CategoryOf(err) == safeerrors.CategoryTimeout
}

func isTransientPreWriteReadError(err error) bool {
	switch advancedmd.CategoryOf(err) {
	case safeerrors.CategoryNetwork, safeerrors.CategoryUnavailable:
		return true
	default:
		return false
	}
}

func failureOutcome(err error) MutationOutcome {
	switch advancedmd.CategoryOf(err) {
	case safeerrors.CategoryUnavailable, safeerrors.CategoryAuthentication:
		return MutationUnavailable
	default:
		return MutationFailed
	}
}

func mutationLabel(outcome MutationOutcome, succeeded bool) string {
	switch {
	case outcome != "":
		return string(outcome)
	case succeeded:
		return "success"
	default:
		return "failed"
	}
}

func subscriberNumber(selfPay bool, subscriberNum string) string {
	if selfPay && strings.TrimSpace(subscriberNum) == "" {
		return "0000"
	}
	return subscriberNum
}

func decideInsurance(planID, coverage string, office *domain.OfficeConfig, dob domain.DOB, asOf time.Time) insurance.InsuranceDecision {
	if coverage == "" {
		coverage = "medical"
	}
	return insurance.DecidePlan(planID, coverage, office, dob, asOf)
}

func recordMutation(operation, outcome string) {
	log.Printf("patient-mutation operation=%s category=%s", operation, outcome)
}
