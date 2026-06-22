package main

import (
	"strings"
	"testing"
	"time"
)

func makeValidRequest(eventOccurredAt string) createClaimRequest {
	return createClaimRequest{
		ShipmentNo:         "SHIP-TEST-001",
		StoreName:          "Test Store",
		ContactName:        "Test Contact",
		EventType:          "temperature",
		TemperatureCelsius: 8.5,
		RequestedAmount:    500,
		Description:        "Test description with enough length",
		EventOccurredAt:    eventOccurredAt,
	}
}

func TestLoadValidityConfig(t *testing.T) {
	t.Setenv("CLAIM_VALIDITY_HOURS", "48")
	if val := loadValidityConfig(); val != 48 {
		t.Errorf("expected 48, got %d", val)
	}

	t.Setenv("CLAIM_VALIDITY_HOURS", "invalid")
	if val := loadValidityConfig(); val != 72 {
		t.Errorf("expected default 72, got %d", val)
	}

	t.Setenv("CLAIM_VALIDITY_HOURS", "")
	if val := loadValidityConfig(); val != 72 {
		t.Errorf("expected default 72, got %d", val)
	}
}

func TestValidateCreateRequest_EventTimeRequired(t *testing.T) {
	claimValidityHours = 72
	now := time.Now()

	req := makeValidRequest("")
	_, err := validateCreateRequest(req, now)
	if err == nil {
		t.Error("expected error for missing event time")
	}
	if !strings.Contains(err.Error(), "event occurred time is required") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestValidateCreateRequest_InvalidEventTime(t *testing.T) {
	claimValidityHours = 72
	now := time.Now()

	req := makeValidRequest("invalid-time")
	_, err := validateCreateRequest(req, now)
	if err == nil {
		t.Error("expected error for invalid event time format")
	}
	if !strings.Contains(err.Error(), "invalid event occurred time format") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestValidateCreateRequest_FutureEventTime(t *testing.T) {
	claimValidityHours = 72
	now := time.Now()

	futureTime := now.Add(1 * time.Hour).Format(time.RFC3339)
	req := makeValidRequest(futureTime)
	_, err := validateCreateRequest(req, now)
	if err == nil {
		t.Error("expected error for future event time")
	}
	if !strings.Contains(err.Error(), "cannot be in the future") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestValidateCreateRequest_OverdueClaim(t *testing.T) {
	claimValidityHours = 72
	now := time.Now()

	overdueTime := now.Add(-80 * time.Hour).Format(time.RFC3339)
	req := makeValidRequest(overdueTime)
	_, err := validateCreateRequest(req, now)
	if err == nil {
		t.Error("expected error for overdue claim")
	}
	if !strings.Contains(err.Error(), "overdue") {
		t.Errorf("expected 'overdue' in error, got: %v", err)
	}
	if !strings.Contains(err.Error(), "72") {
		t.Errorf("expected validity period '72' in error, got: %v", err)
	}
}

func TestValidateCreateRequest_ValidClaim(t *testing.T) {
	claimValidityHours = 72
	now := time.Now()

	validTime := now.Add(-2 * time.Hour).Format(time.RFC3339)
	req := makeValidRequest(validTime)
	eventTime, err := validateCreateRequest(req, now)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if eventTime.IsZero() {
		t.Error("expected valid event time")
	}
}

func TestValidateCreateRequest_LocalDateTimeFormat(t *testing.T) {
	claimValidityHours = 72
	now := time.Now()

	validTime := now.Add(-24 * time.Hour).Format("2006-01-02T15:04")
	req := makeValidRequest(validTime)
	eventTime, err := validateCreateRequest(req, now)
	if err != nil {
		t.Errorf("unexpected error for local datetime format: %v", err)
	}
	if eventTime.IsZero() {
		t.Error("expected valid event time")
	}
}

func TestValidateCreateRequest_RFC3339Nano_WithMilliseconds(t *testing.T) {
	claimValidityHours = 72
	now := time.Now()

	eventTime := now.Add(-2 * time.Hour)
	msFormat := eventTime.Format(time.RFC3339Nano)
	req := makeValidRequest(msFormat)
	result, err := validateCreateRequest(req, now)
	if err != nil {
		t.Errorf("unexpected error for RFC3339Nano with ms: %v", err)
	}
	if result.Sub(eventTime).Abs() > time.Millisecond {
		t.Errorf("parsed time %v differs from input %v", result, eventTime)
	}
}

func TestValidateCreateRequest_SavedTimestampPreservesMilliseconds(t *testing.T) {
	claimValidityHours = 72

	submittedAt := time.Now().Truncate(time.Second).Add(500 * time.Millisecond)
	eventTime := submittedAt.Add(-2 * time.Hour).Truncate(time.Second).Add(123 * time.Millisecond)

	req := makeValidRequest(eventTime.Format(time.RFC3339Nano))
	parsedEventTime, err := validateCreateRequest(req, submittedAt)
	if err != nil {
		t.Fatalf("validation failed: %v", err)
	}

	savedCreatedAt := submittedAt.Format(time.RFC3339Nano)
	savedEventAt := parsedEventTime.Format(time.RFC3339Nano)

	reparsedCreatedAt, _ := time.Parse(time.RFC3339Nano, savedCreatedAt)
	reparsedEventAt, _ := time.Parse(time.RFC3339Nano, savedEventAt)

	if !reparsedCreatedAt.Equal(submittedAt) {
		t.Errorf("CreatedAt lost precision: stored %v != original %v", reparsedCreatedAt, submittedAt)
	}
	if !reparsedEventAt.Equal(parsedEventTime) {
		t.Errorf("EventOccurredAt lost precision: stored %v != original %v", reparsedEventAt, parsedEventTime)
	}

	submitDelay := reparsedCreatedAt.Sub(reparsedEventAt)
	validityDuration := time.Duration(claimValidityHours) * time.Hour
	if submitDelay >= validityDuration {
		t.Errorf("after round-trip, submitDelay=%v should be < validity=%v", submitDelay, validityDuration)
	}
}

func TestValidateCreateRequest_BoundaryWithMillisecondPrecision(t *testing.T) {
	claimValidityHours = 72

	base := time.Now().Truncate(time.Second)

	cases := []struct {
		name        string
		eventOffset time.Duration
		expectErr   bool
	}{
		{"1ms before deadline", -72*time.Hour + 1*time.Millisecond, false},
		{"exactly at deadline", -72 * time.Hour, true},
		{"1ms after deadline", -72*time.Hour - 1*time.Millisecond, true},
		{"1s before deadline", -72*time.Hour + 1*time.Second, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			eventTime := base.Add(tc.eventOffset)
			req := makeValidRequest(eventTime.Format(time.RFC3339Nano))
			_, err := validateCreateRequest(req, base)
			if tc.expectErr && err == nil {
				t.Errorf("expected rejection but got acceptance for %v", tc.eventOffset)
			}
			if !tc.expectErr && err != nil {
				t.Errorf("expected acceptance but got error for %v: %v", tc.eventOffset, err)
			}
		})
	}
}

func TestValidateCreateRequest_ExactlyAtDeadline_Rejected(t *testing.T) {
	claimValidityHours = 72
	now := time.Now()

	eventTime := now.Add(-72 * time.Hour)
	req := makeValidRequest(eventTime.Format(time.RFC3339))
	_, err := validateCreateRequest(req, now)
	if err == nil {
		t.Error("expected error for claim exactly at deadline (remaining=0)")
	}
	if !strings.Contains(err.Error(), "overdue") {
		t.Errorf("expected 'overdue' for boundary case, got: %v", err)
	}
}

func TestValidateCreateRequest_OneSecondBeforeDeadline_Accepted(t *testing.T) {
	claimValidityHours = 72
	now := time.Now()

	eventTime := now.Add(-72*time.Hour + 1*time.Second)
	req := makeValidRequest(eventTime.Format(time.RFC3339))
	result, err := validateCreateRequest(req, now)
	if err != nil {
		t.Errorf("expected acceptance for claim 1s before deadline, got: %v", err)
	}
	if result.IsZero() {
		t.Error("expected valid event time")
	}
}

func TestValidateCreateRequest_ConsistentTimestampForValidationAndSave(t *testing.T) {
	claimValidityHours = 72

	submittedAt := time.Now()

	eventTime := submittedAt.Add(-71*time.Hour - 59*time.Minute - 30*time.Second)
	req := makeValidRequest(eventTime.Format(time.RFC3339))

	result, err := validateCreateRequest(req, submittedAt)
	if err != nil {
		t.Fatalf("expected acceptance, got: %v", err)
	}

	submitDelay := submittedAt.Sub(result)
	validityDuration := time.Duration(claimValidityHours) * time.Hour
	if submitDelay > validityDuration {
		t.Errorf("inconsistency: validation passed but submitDelay=%v exceeds validity=%v",
			submitDelay, validityDuration)
	}
}

func TestValidateCreateRequest_SimulatedRaceCondition(t *testing.T) {
	claimValidityHours = 72

	submittedAt := time.Now()

	eventTime := submittedAt.Add(-71*time.Hour - 59*time.Minute - 59*time.Second)
	req := makeValidRequest(eventTime.Format(time.RFC3339))

	result, err := validateCreateRequest(req, submittedAt)
	if err != nil {
		t.Fatalf("validation should pass with submittedAt, got: %v", err)
	}

	createdAt := submittedAt

	submitDelay := createdAt.Sub(result)
	validityDuration := time.Duration(claimValidityHours) * time.Hour
	if submitDelay > validityDuration {
		t.Errorf("TOCTOU bug: claim passed validation but appears overdue with createdAt. "+
			"submitDelay=%v, validity=%v", submitDelay, validityDuration)
	}
}

func TestValidateCreateRequest_SimulatedRaceCondition_OldBug(t *testing.T) {
	claimValidityHours = 72

	validationTime := time.Now()

	eventTime := validationTime.Add(-71*time.Hour - 59*time.Minute - 59*time.Second)
	req := makeValidRequest(eventTime.Format(time.RFC3339))

	_, err := validateCreateRequest(req, validationTime)
	if err != nil {
		t.Fatalf("validation should pass, got: %v", err)
	}

	saveTime := validationTime.Add(2 * time.Second)

	submitDelay := saveTime.Sub(eventTime)
	validityDuration := time.Duration(claimValidityHours) * time.Hour

	if submitDelay > validityDuration {
		t.Logf("Confirmed: with separate time.Now() calls, claim would appear overdue. "+
			"validationTime=%v, saveTime=%v, submitDelay=%v, validity=%v",
			validationTime, saveTime, submitDelay, validityDuration)
	}
}
