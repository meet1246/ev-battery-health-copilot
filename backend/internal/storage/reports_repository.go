package storage

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/models"
)

// ErrNotFound is returned when a report id does not exist.
var ErrNotFound = errors.New("report not found")

// Save inserts a report and returns its new id.
func (r *Repository) Save(report *models.SavedReport) (int64, error) {
	analysisJSON, err := json.Marshal(report.Analysis)
	if err != nil {
		return 0, fmt.Errorf("marshal analysis: %w", err)
	}
	factorsJSON, err := json.Marshal(report.RiskFactors)
	if err != nil {
		return 0, fmt.Errorf("marshal risk factors: %w", err)
	}
	reportJSON, err := json.Marshal(report.AgentReport)
	if err != nil {
		return 0, fmt.Errorf("marshal agent report: %w", err)
	}

	res, err := r.db.Exec(
		`INSERT INTO reports
			(session_name, created_at, record_count, battery_health_score, risk_level,
			 estimated_degradation_percent, analysis_json, risk_factors_json, agent_report_json)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		report.SessionName, report.CreatedAt, report.RecordCount, report.BatteryHealthScore,
		report.RiskLevel, report.EstimatedDegradationPercent,
		string(analysisJSON), string(factorsJSON), string(reportJSON),
	)
	if err != nil {
		return 0, fmt.Errorf("insert report: %w", err)
	}
	return res.LastInsertId()
}

// List returns report summaries, newest first.
func (r *Repository) List() ([]models.ReportSummary, error) {
	rows, err := r.db.Query(
		`SELECT id, session_name, created_at, record_count, battery_health_score,
		        risk_level, estimated_degradation_percent
		 FROM reports
		 ORDER BY id DESC`,
	)
	if err != nil {
		return nil, fmt.Errorf("query reports: %w", err)
	}
	defer rows.Close()

	summaries := []models.ReportSummary{}
	for rows.Next() {
		var s models.ReportSummary
		if err := rows.Scan(
			&s.ID, &s.SessionName, &s.CreatedAt, &s.RecordCount,
			&s.BatteryHealthScore, &s.RiskLevel, &s.EstimatedDegradationPercent,
		); err != nil {
			return nil, fmt.Errorf("scan report row: %w", err)
		}
		summaries = append(summaries, s)
	}
	return summaries, rows.Err()
}

// Get returns the full report for an id, or ErrNotFound.
func (r *Repository) Get(id int64) (*models.SavedReport, error) {
	var (
		report                                models.SavedReport
		analysisJSON, factorsJSON, reportJSON string
	)
	err := r.db.QueryRow(
		`SELECT id, session_name, created_at, record_count, battery_health_score,
		        risk_level, estimated_degradation_percent,
		        analysis_json, risk_factors_json, agent_report_json
		 FROM reports WHERE id = ?`, id,
	).Scan(
		&report.ID, &report.SessionName, &report.CreatedAt, &report.RecordCount,
		&report.BatteryHealthScore, &report.RiskLevel, &report.EstimatedDegradationPercent,
		&analysisJSON, &factorsJSON, &reportJSON,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("query report: %w", err)
	}

	if err := json.Unmarshal([]byte(analysisJSON), &report.Analysis); err != nil {
		return nil, fmt.Errorf("unmarshal analysis: %w", err)
	}
	if err := json.Unmarshal([]byte(factorsJSON), &report.RiskFactors); err != nil {
		return nil, fmt.Errorf("unmarshal risk factors: %w", err)
	}
	if err := json.Unmarshal([]byte(reportJSON), &report.AgentReport); err != nil {
		return nil, fmt.Errorf("unmarshal agent report: %w", err)
	}
	return &report, nil
}

// Delete removes a report by id, returning ErrNotFound if it does not exist.
func (r *Repository) Delete(id int64) error {
	res, err := r.db.Exec(`DELETE FROM reports WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete report: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
