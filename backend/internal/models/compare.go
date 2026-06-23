package models

// SessionSummary is one analyzed session in a comparison.
type SessionSummary struct {
	Analysis    BatteryAnalysis `json:"analysis"`
	RiskFactors []RiskFactor    `json:"risk_factors"`
}

// CompareResponse is the success body for POST /api/compare.
type CompareResponse struct {
	Success bool           `json:"success"`
	A       SessionSummary `json:"a"`
	B       SessionSummary `json:"b"`
}
