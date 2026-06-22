package main

import (
	"strings"
	"testing"
	"time"
)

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

	req := createClaimRequest{
		ShipmentNo:         "SHIP-TEST-001",
		StoreName:          "Test Store",
		ContactName:        "Test Contact",
		EventType:          "temperature",
		TemperatureCelsius: 8.5,
		RequestedAmount:    500,
		Description:        "Test description with enough length",
		EventOccurredAt:    "",
	}

	_, err := validateCreateRequest(req)
	if err == nil {
		t.Error("expected error for missing event time")
	}
	if !strings.Contains(err.Error(), "event occurred time is required") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestValidateCreateRequest_InvalidEventTime(t *testing.T) {
	claimValidityHours = 72

	req := createClaimRequest{
		ShipmentNo:         "SHIP-TEST-001",
		StoreName:          "Test Store",
		ContactName:        "Test Contact",
		EventType:          "temperature",
		TemperatureCelsius: 8.5,
		RequestedAmount:    500,
		Description:        "Test description with enough length",
		EventOccurredAt:    "invalid-time",
	}

	_, err := validateCreateRequest(req)
	if err == nil {
		t.Error("expected error for invalid event time format")
	}
	if !strings.Contains(err.Error(), "invalid event occurred time format") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestValidateCreateRequest_FutureEventTime(t *testing.T) {
	claimValidityHours = 72

	futureTime := time.Now().Add(1 * time.Hour).Format(time.RFC3339)
	req := createClaimRequest{
		ShipmentNo:         "SHIP-TEST-001",
		StoreName:          "Test Store",
		ContactName:        "Test Contact",
		EventType:          "temperature",
		TemperatureCelsius: 8.5,
		RequestedAmount:    500,
		Description:        "Test description with enough length",
		EventOccurredAt:    futureTime,
	}

	_, err := validateCreateRequest(req)
	if err == nil {
		t.Error("expected error for future event time")
	}
	if !strings.Contains(err.Error(), "cannot be in the future") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestValidateCreateRequest_OverdueClaim(t *testing.T) {
	claimValidityHours = 72

	overdueTime := time.Now().Add(-80 * time.Hour).Format(time.RFC3339)
	req := createClaimRequest{
		ShipmentNo:         "SHIP-TEST-001",
		StoreName:          "Test Store",
		ContactName:        "Test Contact",
		EventType:          "temperature",
		TemperatureCelsius: 8.5,
		RequestedAmount:    500,
		Description:        "Test description with enough length",
		EventOccurredAt:    overdueTime,
	}

	_, err := validateCreateRequest(req)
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

	validTime := time.Now().Add(-2 * time.Hour).Format(time.RFC3339)
	req := createClaimRequest{
		ShipmentNo:         "SHIP-TEST-001",
		StoreName:          "Test Store",
		ContactName:        "Test Contact",
		EventType:          "temperature",
		TemperatureCelsius: 8.5,
		RequestedAmount:    500,
		Description:        "Test description with enough length",
		EventOccurredAt:    validTime,
	}

	eventTime, err := validateCreateRequest(req)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if eventTime.IsZero() {
		t.Error("expected valid event time")
	}
}

func TestValidateCreateRequest_LocalDateTimeFormat(t *testing.T) {
	claimValidityHours = 72

	validTime := time.Now().Add(-24 * time.Hour).Format("2006-01-02T15:04")
	req := createClaimRequest{
		ShipmentNo:         "SHIP-TEST-001",
		StoreName:          "Test Store",
		ContactName:        "Test Contact",
		EventType:          "temperature",
		TemperatureCelsius: 8.5,
		RequestedAmount:    500,
		Description:        "Test description with enough length",
		EventOccurredAt:    validTime,
	}

	eventTime, err := validateCreateRequest(req)
	if err != nil {
		t.Errorf("unexpected error for local datetime format: %v", err)
	}
	if eventTime.IsZero() {
		t.Error("expected valid event time")
	}
}
