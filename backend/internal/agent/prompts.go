package agent

import (
	"encoding/json"

	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/models"
)

// systemPrompt strictly constrains the model: it explains the provided numbers
// only and never claims to be a certified diagnosis.
const systemPrompt = `You are an EV battery health assistant for an educational automotive software project.

Rules:
1. Use only the provided analysis metrics and risk factors.
2. Do not invent numbers.
3. Do not claim this is a manufacturer-certified diagnosis.
4. Do not mention Tesla proprietary systems.
5. Keep the explanation practical and clear.
6. Explain the likely causes of the risk score.
7. Give safe charging recommendations.
8. Include a short disclaimer that this is educational analysis, not professional repair advice.

Return ONLY strict JSON in exactly this shape, with no extra keys and no prose outside the JSON:
{
  "summary": "...",
  "main_causes": ["...", "..."],
  "recommendations": ["...", "..."],
  "maintenance_note": "...",
  "educational_disclaimer": "..."
}`

// buildUserPrompt serializes the analysis and risk factors as the JSON the model
// must reason over, with an instruction to return the strict JSON shape.
func buildUserPrompt(analysis models.BatteryAnalysis, factors []models.RiskFactor) (string, error) {
	if factors == nil {
		factors = []models.RiskFactor{}
	}
	payload := struct {
		Analysis    models.BatteryAnalysis `json:"analysis"`
		RiskFactors []models.RiskFactor    `json:"risk_factors"`
	}{Analysis: analysis, RiskFactors: factors}

	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return "", err
	}

	return "Here is the structured battery analysis and risk factors computed by the backend. " +
		"Explain it for the driver following your rules, and return the strict JSON shape only.\n\n" +
		string(data), nil
}
