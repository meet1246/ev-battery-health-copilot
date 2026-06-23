// API response shapes for the EV Battery Health Copilot backend.

import type { TelemetryRecord, ValidationError } from './telemetry'
import type { BatteryAnalysis, RiskFactor, AgentReport } from './analysis'

export interface HealthResponse {
  status: string
  service: string
  version: string
}

export interface UploadResponse {
  success: boolean
  record_count: number
  records: TelemetryRecord[]
  validation_errors: ValidationError[]
}

export interface AnalyzeResponse {
  success: boolean
  records?: TelemetryRecord[]
  analysis?: BatteryAnalysis
  risk_factors?: RiskFactor[]
  agent_report?: AgentReport
  // "openai" when the LLM produced the report, otherwise "mock".
  agent_source?: string
  // Present when the CSV failed validation instead of being analyzed.
  validation_errors?: ValidationError[]
}

export interface AskResponse {
  success: boolean
  answer?: string
  // "openai" when the LLM answered, otherwise "mock".
  agent_source?: string
  error?: string
}

// Envelope the backend returns for structural failures (bad headers, etc.).
export interface ApiErrorEnvelope {
  error: string
  details?: string[]
}
