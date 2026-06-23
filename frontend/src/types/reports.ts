import type { BatteryAnalysis, RiskFactor, AgentReport } from './analysis'

export interface ReportSummary {
  id: number
  session_name: string
  created_at: string
  record_count: number
  battery_health_score: number
  risk_level: string
  estimated_degradation_percent: number
}

export interface SavedReport extends ReportSummary {
  analysis: BatteryAnalysis
  risk_factors: RiskFactor[]
  agent_report: AgentReport
}

export interface SaveReportResult {
  success: boolean
  report_id?: number
  error?: string
}
