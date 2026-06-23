package models

// AskRequest is the body for POST /api/ask.
type AskRequest struct {
	Question string `json:"question"`
}

// AskResponse is the success body for POST /api/ask. Failures use the
// standardized ErrorResponse envelope instead.
type AskResponse struct {
	Success     bool   `json:"success"`
	Answer      string `json:"answer,omitempty"`
	AgentSource string `json:"agent_source,omitempty"`
}
