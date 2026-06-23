package models

// Severity levels for a risk factor.
const (
	SeverityLow      = "Low"
	SeverityMedium   = "Medium"
	SeverityHigh     = "High"
	SeverityCritical = "Critical"
)

// Categories for a risk factor.
const (
	CategoryThermal       = "Thermal"
	CategoryCharging      = "Charging"
	CategoryStateOfCharge = "State of Charge"
	CategoryMileage       = "Mileage"
	CategoryGeneral       = "General"
)

// RiskFactor is a human-readable explanation of one contributor to (or
// confirmation of) the battery health score, produced deterministically.
type RiskFactor struct {
	Title          string `json:"title"`
	Severity       string `json:"severity"`
	Evidence       string `json:"evidence"`
	Recommendation string `json:"recommendation"`
	Category       string `json:"category"`
}
