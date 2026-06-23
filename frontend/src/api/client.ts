// Shared configuration for backend API clients.

// Base URL for the Go backend. Configurable via VITE_API_BASE_URL so the
// frontend can target a deployed API without code changes. `||` (not `??`) so an
// empty build-time value — e.g. an unset Docker build arg — falls back too.
export const API_BASE_URL =
  import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080'
