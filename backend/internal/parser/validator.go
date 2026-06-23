package parser

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/models"
)

// RequiredHeaders is the exact, ordered set of CSV columns the parser accepts.
var RequiredHeaders = []string{
	"timestamp", "soc", "battery_temp", "voltage",
	"current", "charging_power", "outside_temp", "mileage", "charger_type",
}

// allowedChargerTypes is the set of valid charger_type values.
var allowedChargerTypes = map[string]bool{
	models.ChargerLevel1: true,
	models.ChargerLevel2: true,
	models.ChargerDCFast: true,
}

// timestampLayouts lists the timestamp formats we accept, tried in order.
var timestampLayouts = []string{
	time.RFC3339,          // 2026-06-01T18:00:00Z
	"2006-01-02T15:04:05", // 2026-06-01T18:00:00 (no zone)
	"2006-01-02 15:04:05", // 2026-06-01 18:00:00
	"2006-01-02 15:04",    // 2026-06-01 18:00
	"2006-01-02T15:04",    // 2026-06-01T18:00
}

// validateHeaders checks the header row matches RequiredHeaders exactly (after
// trimming surrounding whitespace) and returns human-readable problems.
func validateHeaders(headers []string) []string {
	trimmed := make([]string, len(headers))
	for i, h := range headers {
		trimmed[i] = strings.TrimSpace(h)
	}

	if len(trimmed) != len(RequiredHeaders) {
		return []string{fmt.Sprintf(
			"expected %d columns (%s), got %d",
			len(RequiredHeaders), strings.Join(RequiredHeaders, ","), len(trimmed),
		)}
	}

	var problems []string
	for i, want := range RequiredHeaders {
		if trimmed[i] != want {
			problems = append(problems, fmt.Sprintf(
				"column %d should be %q but was %q", i+1, want, trimmed[i],
			))
		}
	}
	return problems
}

// parseTimestamp returns the first layout that successfully parses value.
func parseTimestamp(value string) (time.Time, bool) {
	for _, layout := range timestampLayouts {
		if ts, err := time.Parse(layout, value); err == nil {
			return ts, true
		}
	}
	return time.Time{}, false
}

// parseFloatField trims and parses a float, reporting ok=false for empty or
// non-numeric input.
func parseFloatField(value string) (float64, bool) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return 0, false
	}
	v, err := strconv.ParseFloat(trimmed, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

// validateRow parses and validates a single data row, returning the parsed
// record plus any field-level validation errors. The record is only meaningful
// when no errors are returned. line is the 1-based file line number.
func validateRow(line int, fields []string) (models.TelemetryRecord, []models.ValidationError) {
	var (
		rec  models.TelemetryRecord
		errs []models.ValidationError
	)
	add := func(field, msg string) {
		errs = append(errs, models.ValidationError{Row: line, Field: field, Message: msg})
	}

	if len(fields) != len(RequiredHeaders) {
		add("row", fmt.Sprintf("expected %d columns, got %d", len(RequiredHeaders), len(fields)))
		return rec, errs
	}

	// timestamp
	if ts, ok := parseTimestamp(strings.TrimSpace(fields[0])); ok {
		rec.Timestamp = ts
	} else {
		add("timestamp", "timestamp is required and must be a valid date/time")
	}

	// soc (0..100)
	if v, ok := parseFloatField(fields[1]); !ok {
		add("soc", "SOC must be a number")
	} else {
		rec.SOC = v
		if v < 0 || v > 100 {
			add("soc", "SOC must be between 0 and 100")
		}
	}

	// battery_temp (-30..80 Celsius)
	if v, ok := parseFloatField(fields[2]); !ok {
		add("battery_temp", "battery_temp must be a number")
	} else {
		rec.BatteryTemp = v
		if v < -30 || v > 80 {
			add("battery_temp", "battery_temp must be between -30 and 80 Celsius")
		}
	}

	// voltage (> 0)
	if v, ok := parseFloatField(fields[3]); !ok {
		add("voltage", "voltage must be a number")
	} else {
		rec.Voltage = v
		if v <= 0 {
			add("voltage", "voltage must be greater than 0")
		}
	}

	// current (numeric; negative allowed for discharge)
	if v, ok := parseFloatField(fields[4]); !ok {
		add("current", "current must be a number")
	} else {
		rec.Current = v
	}

	// charging_power (>= 0)
	if v, ok := parseFloatField(fields[5]); !ok {
		add("charging_power", "charging_power must be a number")
	} else {
		rec.ChargingPower = v
		if v < 0 {
			add("charging_power", "charging_power must be 0 or greater")
		}
	}

	// outside_temp (-50..60 Celsius)
	if v, ok := parseFloatField(fields[6]); !ok {
		add("outside_temp", "outside_temp must be a number")
	} else {
		rec.OutsideTemp = v
		if v < -50 || v > 60 {
			add("outside_temp", "outside_temp must be between -50 and 60 Celsius")
		}
	}

	// mileage (>= 0)
	if v, ok := parseFloatField(fields[7]); !ok {
		add("mileage", "mileage must be a number")
	} else {
		rec.Mileage = v
		if v < 0 {
			add("mileage", "mileage must be 0 or greater")
		}
	}

	// charger_type (enum)
	charger := strings.TrimSpace(fields[8])
	rec.ChargerType = charger
	if !allowedChargerTypes[charger] {
		add("charger_type", "charger_type must be one of LEVEL_1, LEVEL_2, DC_FAST")
	}

	return rec, errs
}
