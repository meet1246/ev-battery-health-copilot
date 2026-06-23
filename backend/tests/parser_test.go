package tests

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/models"
	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/parser"
)

const header = "timestamp,soc,battery_temp,voltage,current,charging_power,outside_temp,mileage,charger_type"

// validRow returns a single well-formed CSV data row.
func validRow() string {
	return "2026-06-01T08:00:00Z,46.0,22.0,375.0,18.5,7.2,18.0,12450.0,LEVEL_2"
}

// csvFrom assembles a CSV document from the header plus the given data rows.
func csvFrom(rows ...string) string {
	return header + "\n" + strings.Join(rows, "\n") + "\n"
}

// hasFieldError reports whether any validation error targets the given field.
func hasFieldError(errs []models.ValidationError, field string) bool {
	for _, e := range errs {
		if e.Field == field {
			return true
		}
	}
	return false
}

func TestValidCSVParses(t *testing.T) {
	csv := csvFrom(
		validRow(),
		"2026-06-01T08:05:00Z,47.5,22.5,376.0,120.0,45.10,18.1,12450.0,DC_FAST",
	)

	records, validationErrors, err := parser.ParseTelemetryCSV(strings.NewReader(csv))
	if err != nil {
		t.Fatalf("unexpected structural error: %v", err)
	}
	if len(validationErrors) != 0 {
		t.Fatalf("unexpected validation errors: %v", validationErrors)
	}
	if len(records) != 2 {
		t.Fatalf("expected 2 records, got %d", len(records))
	}
	if records[0].ChargerType != models.ChargerLevel2 {
		t.Errorf("row 0 charger = %q, want LEVEL_2", records[0].ChargerType)
	}
	if records[0].SOC != 46.0 {
		t.Errorf("row 0 SOC = %v, want 46.0", records[0].SOC)
	}
	if records[1].ChargerType != models.ChargerDCFast {
		t.Errorf("row 1 charger = %q, want DC_FAST", records[1].ChargerType)
	}
}

func TestMissingRequiredHeaderReturnsError(t *testing.T) {
	// charger_type column is missing.
	badHeader := "timestamp,soc,battery_temp,voltage,current,charging_power,outside_temp,mileage"
	csv := badHeader + "\n" + validRow() + "\n"

	_, _, err := parser.ParseTelemetryCSV(strings.NewReader(csv))
	if err == nil {
		t.Fatal("expected a structural error for a missing header")
	}
	var pe *parser.ParseError
	if !errors.As(err, &pe) {
		t.Fatalf("expected *parser.ParseError, got %T", err)
	}
}

func TestEmptyCSVReturnsError(t *testing.T) {
	_, _, err := parser.ParseTelemetryCSV(strings.NewReader(""))
	if err == nil {
		t.Fatal("expected an error for an empty CSV")
	}
}

func TestInvalidSOCReturnsValidationError(t *testing.T) {
	row := "2026-06-01T08:00:00Z,150.0,22.0,375.0,18.5,7.2,18.0,12450.0,LEVEL_2"

	records, validationErrors, err := parser.ParseTelemetryCSV(strings.NewReader(csvFrom(row)))
	if err != nil {
		t.Fatalf("unexpected structural error: %v", err)
	}
	if len(records) != 0 {
		t.Fatalf("expected 0 records on validation failure, got %d", len(records))
	}
	if !hasFieldError(validationErrors, "soc") {
		t.Fatalf("expected a soc validation error, got %v", validationErrors)
	}
}

func TestInvalidChargerTypeReturnsValidationError(t *testing.T) {
	row := "2026-06-01T08:00:00Z,46.0,22.0,375.0,18.5,7.2,18.0,12450.0,SUPERCHARGER"

	_, validationErrors, err := parser.ParseTelemetryCSV(strings.NewReader(csvFrom(row)))
	if err != nil {
		t.Fatalf("unexpected structural error: %v", err)
	}
	if !hasFieldError(validationErrors, "charger_type") {
		t.Fatalf("expected a charger_type validation error, got %v", validationErrors)
	}
}

func TestInvalidTimestampReturnsValidationError(t *testing.T) {
	row := "not-a-timestamp,46.0,22.0,375.0,18.5,7.2,18.0,12450.0,LEVEL_2"

	_, validationErrors, err := parser.ParseTelemetryCSV(strings.NewReader(csvFrom(row)))
	if err != nil {
		t.Fatalf("unexpected structural error: %v", err)
	}
	if !hasFieldError(validationErrors, "timestamp") {
		t.Fatalf("expected a timestamp validation error, got %v", validationErrors)
	}
}

func TestNegativeMileageReturnsValidationError(t *testing.T) {
	row := "2026-06-01T08:00:00Z,46.0,22.0,375.0,18.5,7.2,18.0,-5.0,LEVEL_2"

	_, validationErrors, err := parser.ParseTelemetryCSV(strings.NewReader(csvFrom(row)))
	if err != nil {
		t.Fatalf("unexpected structural error: %v", err)
	}
	if !hasFieldError(validationErrors, "mileage") {
		t.Fatalf("expected a mileage validation error, got %v", validationErrors)
	}
}

func TestSampleFileHasAtLeast100Records(t *testing.T) {
	file, err := os.Open("../data/sample_ev_data.csv")
	if err != nil {
		t.Fatalf("cannot open sample data file: %v", err)
	}
	defer file.Close()

	records, validationErrors, err := parser.ParseTelemetryCSV(file)
	if err != nil {
		t.Fatalf("structural error parsing sample data: %v", err)
	}
	if len(validationErrors) != 0 {
		t.Fatalf("sample data has validation errors: %v", validationErrors)
	}
	if len(records) < 100 {
		t.Fatalf("expected at least 100 records in sample data, got %d", len(records))
	}
}
