// Client for the backend health endpoint.

import { API_BASE_URL } from './client'
import type { HealthResponse } from '../types/api'

/**
 * Fetches the backend health status.
 *
 * Throws if the backend is unreachable, responds non-2xx, or the request exceeds
 * the timeout. Callers treat any thrown error as "unavailable".
 */
export async function fetchHealth(timeoutMs = 4000): Promise<HealthResponse> {
  const controller = new AbortController()
  const timeout = setTimeout(() => controller.abort(), timeoutMs)

  try {
    const response = await fetch(`${API_BASE_URL}/api/health`, {
      signal: controller.signal,
      headers: { Accept: 'application/json' },
    })

    if (!response.ok) {
      throw new Error(`Health check failed with status ${response.status}`)
    }

    return (await response.json()) as HealthResponse
  } finally {
    clearTimeout(timeout)
  }
}
