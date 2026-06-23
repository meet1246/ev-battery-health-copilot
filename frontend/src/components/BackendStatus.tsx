import { useEffect, useState } from 'react'

import { fetchHealth } from '../api/healthApi'
import type { HealthResponse } from '../types/api'

type ConnectionState = 'loading' | 'connected' | 'unavailable'

// How often to re-check the backend so the badge reflects live status.
const POLL_INTERVAL_MS = 5000

const STATE_STYLES: Record<
  ConnectionState,
  { label: string; dot: string; text: string; ring: string }
> = {
  loading: {
    label: 'Checking backend…',
    dot: 'bg-amber-400',
    text: 'text-amber-300',
    ring: 'ring-amber-400/30',
  },
  connected: {
    label: 'Backend connected',
    dot: 'bg-emerald-400',
    text: 'text-emerald-300',
    ring: 'ring-emerald-400/30',
  },
  unavailable: {
    label: 'Backend unavailable',
    dot: 'bg-rose-500',
    text: 'text-rose-300',
    ring: 'ring-rose-500/30',
  },
}

export default function BackendStatus() {
  const [state, setState] = useState<ConnectionState>('loading')
  const [health, setHealth] = useState<HealthResponse | null>(null)

  useEffect(() => {
    let cancelled = false

    async function check() {
      try {
        const result = await fetchHealth()
        if (cancelled) return
        setHealth(result)
        setState('connected')
      } catch {
        if (cancelled) return
        setHealth(null)
        setState('unavailable')
      }
    }

    check()
    const interval = setInterval(check, POLL_INTERVAL_MS)

    return () => {
      cancelled = true
      clearInterval(interval)
    }
  }, [])

  const styles = STATE_STYLES[state]

  return (
    <div className="inline-flex items-center gap-3 rounded-xl border border-white/10 bg-white/5 px-4 py-3 backdrop-blur">
      <span className="relative flex h-3 w-3">
        {state === 'connected' && (
          <span className="absolute inline-flex h-full w-full animate-ping rounded-full bg-emerald-400 opacity-60" />
        )}
        <span
          className={`relative inline-flex h-3 w-3 rounded-full ring-4 ${styles.dot} ${styles.ring}`}
        />
      </span>

      <div className="flex flex-col">
        <span className={`text-sm font-medium ${styles.text}`}>{styles.label}</span>
        {state === 'connected' && health && (
          <span className="text-xs text-slate-400">
            {health.service} · v{health.version}
          </span>
        )}
        {state === 'unavailable' && (
          <span className="text-xs text-slate-500">
            Start the Go API on port 8080
          </span>
        )}
      </div>
    </div>
  )
}
