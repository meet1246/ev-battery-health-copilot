package risk

// Recommendation text is kept here, separate from the rule logic in
// risk_engine.go, so wording can be tuned without touching the rules.
const (
	recAvoidHotFastCharge = "Avoid repeated fast charging when the battery is already hot. " +
		"Allow the battery to cool before another high-power charging session."

	recSustainedHeat = "Reduce sustained thermal load: charge and park in cooler conditions, " +
		"and avoid back-to-back high-power sessions that keep the pack warm."

	recPreferLevel2 = "Use Level 2 charging for daily charging when possible and reserve " +
		"DC fast charging for long trips."

	recModeratePower = "Prefer moderate charging power for routine top-ups; reserve the " +
		"highest-power charging for occasional long trips."

	recKeep20to80 = "For daily use, keep charge closer to 20–80% unless extra range is needed."

	recAvoidDeepDischarge = "Avoid running the battery very low frequently. Recharge before " +
		"reaching single-digit SOC when possible."

	recMileageAging = "Higher accumulated stress and mileage naturally age the pack. " +
		"Maintaining moderate charging and thermal habits helps slow further degradation."

	recHealthyContinue = "Continue using moderate charging habits and monitor temperature " +
		"during charging."
)
