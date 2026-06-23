// Client for the saved-reports endpoints.

import { API_BASE_URL } from './client'
import { ApiError } from './batteryApi'
import type {
  ReportSummary,
  SavedReport,
  SaveReportResult,
} from '../types/reports'

async function getJSON<T>(path: string): Promise<T> {
  let response: Response
  try {
    response = await fetch(`${API_BASE_URL}${path}`)
  } catch {
    throw new ApiError('Backend unavailable — make sure the API is running on port 8080.')
  }

  const data = await response.json().catch(() => null)
  if (!response.ok) {
    const message =
      data && typeof data === 'object' && 'error' in data
        ? String((data as { error: unknown }).error)
        : `Request failed (HTTP ${response.status})`
    throw new ApiError(message)
  }
  return data as T
}

/** Saves the latest analysis. Returns the result (success/error are inline). */
export async function saveReport(sessionName: string): Promise<SaveReportResult> {
  let response: Response
  try {
    response = await fetch(`${API_BASE_URL}/api/reports`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ session_name: sessionName }),
    })
  } catch {
    throw new ApiError('Backend unavailable — make sure the API is running on port 8080.')
  }
  return (await response.json()) as SaveReportResult
}

/** Lists saved report summaries (newest first). */
export async function listReports(): Promise<ReportSummary[]> {
  const data = await getJSON<{ success: boolean; reports: ReportSummary[]; error?: string }>(
    '/api/reports',
  )
  if (!data.success) {
    throw new ApiError(data.error ?? 'Could not list reports.')
  }
  return data.reports
}

/** Fetches a full saved report by id. */
export async function getReport(id: number): Promise<SavedReport> {
  const data = await getJSON<{ success: boolean; report?: SavedReport; error?: string }>(
    `/api/reports/${id}`,
  )
  if (!data.success || !data.report) {
    throw new ApiError(data.error ?? 'Could not load report.')
  }
  return data.report
}

/** Deletes a saved report by id. */
export async function deleteReport(id: number): Promise<void> {
  let response: Response
  try {
    response = await fetch(`${API_BASE_URL}/api/reports/${id}`, { method: 'DELETE' })
  } catch {
    throw new ApiError('Backend unavailable — make sure the API is running on port 8080.')
  }
  const data = (await response.json()) as { success: boolean; error?: string }
  if (!data.success) {
    throw new ApiError(data.error ?? 'Could not delete report.')
  }
}
