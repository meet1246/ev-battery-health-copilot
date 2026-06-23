// Client for the telemetry upload and analysis endpoints.

import { API_BASE_URL } from './client'
import type {
  UploadResponse,
  AnalyzeResponse,
  AskResponse,
  ApiErrorEnvelope,
} from '../types/api'
import type { CompareResponse } from '../types/compare'

// ApiError carries a user-facing message plus optional detail lines. Thrown when
// the backend is unreachable or rejects a request structurally.
export class ApiError extends Error {
  details: string[]

  constructor(message: string, details: string[] = []) {
    super(message)
    this.name = 'ApiError'
    this.details = details
  }
}

// postFile sends a single-file multipart POST and decodes the JSON response,
// converting transport/structural failures into an ApiError.
async function postFile<T>(path: string, file: File): Promise<T> {
  const form = new FormData()
  form.append('file', file)

  let response: Response
  try {
    response = await fetch(`${API_BASE_URL}${path}`, { method: 'POST', body: form })
  } catch {
    throw new ApiError(
      'Backend unavailable — make sure the API is running on port 8080.',
    )
  }

  if (!response.ok) {
    let envelope: ApiErrorEnvelope | null = null
    try {
      envelope = (await response.json()) as ApiErrorEnvelope
    } catch {
      // Non-JSON error body; fall back to a generic message.
    }
    throw new ApiError(
      envelope?.error ?? `Request failed (HTTP ${response.status})`,
      envelope?.details ?? [],
    )
  }

  return (await response.json()) as T
}

/** Uploads a CSV for validation/parsing only. */
export function uploadTelemetry(file: File): Promise<UploadResponse> {
  return postFile<UploadResponse>('/api/upload', file)
}

/** Uploads a CSV and returns records, analysis, risk factors, and the AI report. */
export function analyzeTelemetry(file: File): Promise<AnalyzeResponse> {
  return postFile<AnalyzeResponse>('/api/analyze', file)
}

/** Analyzes two CSVs for a side-by-side comparison (deterministic, no LLM). */
export async function compareTelemetry(
  fileA: File,
  fileB: File,
): Promise<CompareResponse> {
  const form = new FormData()
  form.append('file_a', fileA)
  form.append('file_b', fileB)

  let response: Response
  try {
    response = await fetch(`${API_BASE_URL}/api/compare`, {
      method: 'POST',
      body: form,
    })
  } catch {
    throw new ApiError(
      'Backend unavailable — make sure the API is running on port 8080.',
    )
  }

  if (!response.ok) {
    let envelope: ApiErrorEnvelope | null = null
    try {
      envelope = (await response.json()) as ApiErrorEnvelope
    } catch {
      // non-JSON error body
    }
    throw new ApiError(
      envelope?.error ?? `Compare failed (HTTP ${response.status})`,
      envelope?.details ?? [],
    )
  }

  return (await response.json()) as CompareResponse
}

/**
 * Asks a follow-up question about the latest analysis.
 *
 * The /api/ask endpoint returns an AskResponse (with `success`/`error`) for both
 * 2xx and 4xx, so we read the body regardless of status and only throw on a
 * network failure.
 */
export async function askQuestion(question: string): Promise<AskResponse> {
  let response: Response
  try {
    response = await fetch(`${API_BASE_URL}/api/ask`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ question }),
    })
  } catch {
    throw new ApiError(
      'Backend unavailable — make sure the API is running on port 8080.',
    )
  }

  try {
    return (await response.json()) as AskResponse
  } catch {
    throw new ApiError(`Ask failed (HTTP ${response.status})`)
  }
}
