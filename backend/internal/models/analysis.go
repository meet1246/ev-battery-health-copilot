package models

// BatteryAnalysis is the computed analysis of a telemetry dataset.
//
// Stress scores and the health score are integers in [0, 100]; measurements are
// rounded to one decimal place. Percentages (time_above/below) are 0..100 and
// approximate "time" as the proportion of records meeting the condition.
type BatteryAnalysis struct {
	RecordCount int `json:"record_count"`

	AvgBatteryTemp float64 `json:"avg_battery_temp"`
	MaxBatteryTemp float64 `json:"max_battery_temp"`
	MinBatteryTemp float64 `json:"min_battery_temp"`

	AvgSOC float64 `json:"avg_soc"`
	MaxSOC float64 `json:"max_soc"`
	MinSOC float64 `json:"min_soc"`

	FastChargingEvents int `json:"fast_charging_events"`
	HighTempEvents     int `json:"high_temp_events"`
	LowSOCEvents       int `json:"low_soc_events"`

	TimeAbove80Percent float64 `json:"time_above_80_percent"`
	TimeBelow10Percent float64 `json:"time_below_10_percent"`

	AvgChargingPower float64 `json:"avg_charging_power"`
	MaxChargingPower float64 `json:"max_charging_power"`

	ThermalStressScore  int `json:"thermal_stress_score"`
	ChargingStressScore int `json:"charging_stress_score"`
	SOCStressScore      int `json:"soc_stress_score"`

	EstimatedDegradationPercent float64 `json:"estimated_degradation_percent"`
	BatteryHealthScore          int     `json:"battery_health_score"`
	RiskLevel                   string  `json:"risk_level"`
}

// AnalyzeResponse is the body returned by POST /api/analyze on success. It
// includes the parsed records so the frontend can chart the raw telemetry.
type AnalyzeResponse struct {
	Success     bool              `json:"success"`
	Records     []TelemetryRecord `json:"records"`
	Analysis    BatteryAnalysis   `json:"analysis"`
	RiskFactors []RiskFactor      `json:"risk_factors"`
	AgentReport AgentReport       `json:"agent_report"`
	// AgentSource is "openai" when the LLM produced the report, or "mock".
	AgentSource string `json:"agent_source"`
}
