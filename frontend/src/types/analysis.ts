// Analysis, risk, and agent types mirroring the Go backend models.

export interface BatteryAnalysis {
  record_count: number
  avg_battery_temp: number
  max_battery_temp: number
  min_battery_temp: number
  avg_soc: number
  max_soc: number
  min_soc: number
  fast_charging_events: number
  high_temp_events: number
  low_soc_events: number
  time_above_80_percent: number
  time_below_10_percent: number
  avg_charging_power: number
  max_charging_power: number
  thermal_stress_score: number
  charging_stress_score: number
  soc_stress_score: number
  estimated_degradation_percent: number
  battery_health_score: number
  risk_level: string
}

export interface RiskFactor {
  title: string
  severity: string
  evidence: string
  recommendation: string
  category: string
}

export interface AgentReport {
  summary: string
  main_causes: string[]
  recommendations: string[]
  maintenance_note: string
  educational_disclaimer: string
}
