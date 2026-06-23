package storage

import "database/sql"

// createReportsTable defines the reports schema. Analysis, risk factors, and the
// agent report are stored as JSON text.
const createReportsTable = `
CREATE TABLE IF NOT EXISTS reports (
    id                            INTEGER PRIMARY KEY AUTOINCREMENT,
    session_name                  TEXT    NOT NULL,
    created_at                    TEXT    NOT NULL,
    record_count                  INTEGER NOT NULL,
    battery_health_score          INTEGER NOT NULL,
    risk_level                    TEXT    NOT NULL,
    estimated_degradation_percent REAL    NOT NULL,
    analysis_json                 TEXT    NOT NULL,
    risk_factors_json             TEXT    NOT NULL,
    agent_report_json             TEXT    NOT NULL
);`

// migrate creates the schema if it does not already exist.
func migrate(db *sql.DB) error {
	_, err := db.Exec(createReportsTable)
	return err
}
