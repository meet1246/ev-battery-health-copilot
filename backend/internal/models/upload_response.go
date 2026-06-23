package models

// ValidationError describes a single row/field validation failure so the client
// can point the user at the exact problem.
type ValidationError struct {
	Row     int    `json:"row"`
	Field   string `json:"field"`
	Message string `json:"message"`
}

// UploadResponse is the body returned by POST /api/upload. On success it carries
// the parsed records; on validation failure it carries the row-level errors.
type UploadResponse struct {
	Success          bool              `json:"success"`
	RecordCount      int               `json:"record_count"`
	Records          []TelemetryRecord `json:"records"`
	ValidationErrors []ValidationError `json:"validation_errors"`
}

// ErrorResponse is the standardized error envelope used by every endpoint:
//
//	{ "success": false, "error": "...", "details": [] }
type ErrorResponse struct {
	Success bool     `json:"success"`
	Error   string   `json:"error"`
	Details []string `json:"details"`
}

// NewErrorResponse builds a standardized error envelope with success=false and a
// non-nil details slice (so it always marshals as []).
func NewErrorResponse(message string, details ...string) ErrorResponse {
	if details == nil {
		details = []string{}
	}
	return ErrorResponse{Success: false, Error: message, Details: details}
}
