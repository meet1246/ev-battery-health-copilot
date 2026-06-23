import type { BatteryAnalysis, RiskFactor } from './analysis'

export interface SessionSummary {
  analysis: BatteryAnalysis
  risk_factors: RiskFactor[]
}

export interface CompareResponse {
  success: boolean
  a: SessionSummary
  b: SessionSummary
}
