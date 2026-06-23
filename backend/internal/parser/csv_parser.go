// Package parser reads and validates EV telemetry from CSV input. Parsing
// (structure) and validation (field rules) are kept separate: csv_parser.go owns
// the CSV mechanics, validator.go owns the per-field rules.
package parser

import (
	"encoding/csv"
	"io"

	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/models"
)

// ParseError is a structural problem that prevents parsing the file at all
// (empty file, wrong headers, unreadable CSV) — distinct from per-row
// validation errors, which are returned separately.
type ParseError struct {
	Message string
	Details []string
}

func (e *ParseError) Error() string { return e.Message }

func newParseError(details ...string) *ParseError {
	return &ParseError{Message: "Invalid CSV file", Details: details}
}

// ParseTelemetryCSV reads EV telemetry from r and returns the parsed records and
// any row-level validation errors. A non-nil error is always a *ParseError and
// signals a structural problem that prevented parsing.
//
// Records are returned only when there are zero validation errors; callers
// should treat any validation error as a failed upload. Row numbers in errors
// are 1-based file line numbers (the header is line 1).
func ParseTelemetryCSV(r io.Reader) ([]models.TelemetryRecord, []models.ValidationError, error) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = -1 // count columns ourselves for clearer per-row errors
	reader.TrimLeadingSpace = true

	header, err := reader.Read()
	if err == io.EOF {
		return nil, nil, newParseError("the CSV file is empty")
	}
	if err != nil {
		return nil, nil, newParseError("could not read CSV header: " + err.Error())
	}
	if problems := validateHeaders(header); len(problems) > 0 {
		return nil, nil, newParseError(problems...)
	}

	var (
		records          []models.TelemetryRecord
		validationErrors []models.ValidationError
		line             = 1 // header consumed above
	)

	for {
		fields, readErr := reader.Read()
		if readErr == io.EOF {
			break
		}
		line++
		if readErr != nil {
			// Malformed CSV (e.g. bad quoting). Don't silently ignore it.
			validationErrors = append(validationErrors, models.ValidationError{
				Row:     line,
				Field:   "row",
				Message: "row could not be parsed as CSV: " + readErr.Error(),
			})
			continue
		}

		rec, rowErrs := validateRow(line, fields)
		if len(rowErrs) > 0 {
			validationErrors = append(validationErrors, rowErrs...)
			continue
		}
		records = append(records, rec)
	}

	if line == 1 {
		return nil, nil, newParseError("the CSV file contains headers but no data rows")
	}

	return records, validationErrors, nil
}
