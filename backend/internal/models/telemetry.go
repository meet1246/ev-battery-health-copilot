// Package models defines the core data types shared across the backend.
package models

import "time"

// Charger type values accepted in the charger_type column.
const (
	ChargerLevel1 = "LEVEL_1"
	ChargerLevel2 = "LEVEL_2"
	ChargerDCFast = "DC_FAST"
)

// TelemetryRecord is a single timestamped EV battery telemetry sample parsed
// from one CSV row.
type TelemetryRecord struct {
	Timestamp     time.Time `json:"timestamp"`
	SOC           float64   `json:"soc"`
	BatteryTemp   float64   `json:"battery_temp"`
	Voltage       float64   `json:"voltage"`
	Current       float64   `json:"current"`
	ChargingPower float64   `json:"charging_power"`
	OutsideTemp   float64   `json:"outside_temp"`
	Mileage       float64   `json:"mileage"`
	ChargerType   string    `json:"charger_type"`
}
