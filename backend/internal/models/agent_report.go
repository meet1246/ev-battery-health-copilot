package models

// AgentReport is the plain-language explanation of an analysis, produced by the
// LLM agent or the deterministic mock fallback. It explains the Go-computed
// numbers; it never produces or alters the scores themselves.
type AgentReport struct {
	Summary               string   `json:"summary"`
	MainCauses            []string `json:"main_causes"`
	Recommendations       []string `json:"recommendations"`
	MaintenanceNote       string   `json:"maintenance_note"`
	EducationalDisclaimer string   `json:"educational_disclaimer"`
}
