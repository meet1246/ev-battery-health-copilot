package models

// SavedReport is a persisted analysis report. Created_at is RFC3339 text.
type SavedReport struct {
	ID                          int64           `json:"id"`
	SessionName                 string          `json:"session_name"`
	CreatedAt                   string          `json:"created_at"`
	RecordCount                 int             `json:"record_count"`
	BatteryHealthScore          int             `json:"battery_health_score"`
	RiskLevel                   string          `json:"risk_level"`
	EstimatedDegradationPercent float64         `json:"estimated_degradation_percent"`
	Analysis                    BatteryAnalysis `json:"analysis"`
	RiskFactors                 []RiskFactor    `json:"risk_factors"`
	AgentReport                 AgentReport     `json:"agent_report"`
}

// ReportSummary is the lightweight row returned by the list endpoint.
type ReportSummary struct {
	ID                          int64   `json:"id"`
	SessionName                 string  `json:"session_name"`
	CreatedAt                   string  `json:"created_at"`
	RecordCount                 int     `json:"record_count"`
	BatteryHealthScore          int     `json:"battery_health_score"`
	RiskLevel                   string  `json:"risk_level"`
	EstimatedDegradationPercent float64 `json:"estimated_degradation_percent"`
}

// SaveReportRequest is the body for POST /api/reports.
type SaveReportRequest struct {
	SessionName string `json:"session_name"`
}

// Report endpoint success bodies. Failures use the standardized ErrorResponse.

// SaveReportResponse is returned by POST /api/reports on success.
type SaveReportResponse struct {
	Success  bool  `json:"success"`
	ReportID int64 `json:"report_id,omitempty"`
}

// ListReportsResponse is returned by GET /api/reports on success.
type ListReportsResponse struct {
	Success bool            `json:"success"`
	Reports []ReportSummary `json:"reports"`
}

// GetReportResponse is returned by GET /api/reports/:id on success.
type GetReportResponse struct {
	Success bool         `json:"success"`
	Report  *SavedReport `json:"report,omitempty"`
}

// DeleteReportResponse is returned by DELETE /api/reports/:id on success.
type DeleteReportResponse struct {
	Success bool `json:"success"`
}
