import { useRef, useState } from 'react'
import { Link } from 'react-router-dom'

import { compareTelemetry, ApiError } from '../api/batteryApi'
import type { CompareResponse } from '../types/compare'
import type { BatteryAnalysis } from '../types/analysis'
import RiskLevelBadge from '../components/RiskLevelBadge'

type Status = 'idle' | 'loading' | 'error'

// A labeled .csv picker.
function FilePicker({
  label,
  fileName,
  onSelect,
}: {
  label: string
  fileName: string
  onSelect: (file: File | null) => void
}) {
  const inputRef = useRef<HTMLInputElement>(null)
  return (
    <div className="flex-1 rounded-2xl border border-white/10 bg-white/[0.03] p-5">
      <p className="text-xs font-medium uppercase tracking-wider text-slate-500">
        {label}
      </p>
      <button
        type="button"
        onClick={() => inputRef.current?.click()}
        className="mt-3 w-full rounded-xl border-2 border-dashed border-white/15 px-4 py-6 text-center text-sm text-slate-300 transition hover:border-white/30"
      >
        <input
          ref={inputRef}
          type="file"
          accept=".csv,text/csv"
          className="hidden"
          onChange={(e) => onSelect(e.target.files?.[0] ?? null)}
        />
        {fileName ? (
          <span className="font-medium text-slate-100">{fileName}</span>
        ) : (
          <span>
            Choose a <span className="text-electric-400">.csv</span> file
          </span>
        )}
      </button>
    </div>
  )
}

interface MetricRow {
  label: string
  a: number
  b: number
  suffix?: string
  higherBetter: boolean
}

function buildRows(a: BatteryAnalysis, b: BatteryAnalysis): MetricRow[] {
  return [
    { label: 'Battery Health Score', a: a.battery_health_score, b: b.battery_health_score, higherBetter: true },
    { label: 'Estimated Degradation', a: a.estimated_degradation_percent, b: b.estimated_degradation_percent, suffix: '%', higherBetter: false },
    { label: 'Fast Charging Events', a: a.fast_charging_events, b: b.fast_charging_events, higherBetter: false },
    { label: 'Max Battery Temp', a: a.max_battery_temp, b: b.max_battery_temp, suffix: '°C', higherBetter: false },
    { label: 'Avg Battery Temp', a: a.avg_battery_temp, b: b.avg_battery_temp, suffix: '°C', higherBetter: false },
    { label: 'Time Above 80% SOC', a: a.time_above_80_percent, b: b.time_above_80_percent, suffix: '%', higherBetter: false },
    { label: 'Time Below 10% SOC', a: a.time_below_10_percent, b: b.time_below_10_percent, suffix: '%', higherBetter: false },
    { label: 'Max Charging Power', a: a.max_charging_power, b: b.max_charging_power, suffix: ' kW', higherBetter: false },
  ]
}

function Delta({ row }: { row: MetricRow }) {
  const delta = Math.round((row.b - row.a) * 10) / 10
  if (delta === 0) return <span className="text-slate-500">—</span>
  const better = row.higherBetter ? delta > 0 : delta < 0
  const color = better ? 'text-emerald-300' : 'text-rose-300'
  const sign = delta > 0 ? '+' : ''
  return (
    <span className={color}>
      {sign}
      {delta}
      {row.suffix}
    </span>
  )
}

export default function ComparePage() {
  const [fileA, setFileA] = useState<File | null>(null)
  const [fileB, setFileB] = useState<File | null>(null)
  const [nameA, setNameA] = useState('')
  const [nameB, setNameB] = useState('')
  const [status, setStatus] = useState<Status>('idle')
  const [error, setError] = useState('')
  const [result, setResult] = useState<CompareResponse | null>(null)

  function select(which: 'a' | 'b', file: File | null) {
    setResult(null)
    setError('')
    setStatus('idle')
    if (file && !file.name.toLowerCase().endsWith('.csv')) {
      setError(`Unsupported file type "${file.name}". Please choose a .csv file.`)
      return
    }
    if (which === 'a') {
      setFileA(file)
      setNameA(file?.name ?? '')
    } else {
      setFileB(file)
      setNameB(file?.name ?? '')
    }
  }

  async function compare() {
    if (!fileA || !fileB) return
    setStatus('loading')
    setError('')
    setResult(null)
    try {
      setResult(await compareTelemetry(fileA, fileB))
      setStatus('idle')
    } catch (e) {
      setError(e instanceof ApiError ? e.message : 'Comparison failed.')
      setStatus('error')
    }
  }

  const rows = result ? buildRows(result.a.analysis, result.b.analysis) : []

  return (
    <main className="relative min-h-screen bg-slate-950 text-slate-100">
      <div className="pointer-events-none fixed inset-0 -z-10 overflow-hidden">
        <div className="absolute -top-40 left-1/2 h-[40rem] w-[40rem] -translate-x-1/2 rounded-full bg-electric-500/20 blur-3xl" />
      </div>

      <div className="mx-auto max-w-6xl px-4 py-8 sm:px-6 sm:py-10">
        <header className="flex items-center justify-between gap-4">
          <div>
            <h1 className="text-3xl font-semibold tracking-tight sm:text-4xl">
              Compare Sessions
            </h1>
            <p className="mt-1 text-sm text-slate-400">
              Upload two telemetry CSVs to compare battery health, degradation,
              charging, and temperature side by side.
            </p>
          </div>
          <Link
            to="/"
            className="shrink-0 rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm text-slate-300 transition hover:border-white/20 hover:text-slate-100"
          >
            ← Dashboard
          </Link>
        </header>

        <div className="mt-8 flex flex-col gap-4 sm:flex-row">
          <FilePicker label="Session A" fileName={nameA} onSelect={(f) => select('a', f)} />
          <FilePicker label="Session B" fileName={nameB} onSelect={(f) => select('b', f)} />
        </div>

        <div className="mt-4 flex items-center gap-3">
          <button
            type="button"
            onClick={compare}
            disabled={!fileA || !fileB || status === 'loading'}
            className="inline-flex items-center gap-2 rounded-lg bg-electric-500 px-4 py-2 text-sm font-semibold text-slate-950 transition hover:bg-electric-400 disabled:cursor-not-allowed disabled:opacity-50"
          >
            {status === 'loading' && (
              <span className="h-3 w-3 animate-spin rounded-full border-2 border-slate-950/70 border-t-transparent" />
            )}
            {status === 'loading' ? 'Comparing…' : 'Compare Sessions'}
          </button>
          {error && <span className="text-sm text-rose-300">{error}</span>}
        </div>

        {result && (
          <div className="mt-8 overflow-hidden rounded-2xl border border-white/10">
            <table className="w-full text-sm">
              <thead>
                <tr className="bg-white/[0.04] text-left text-xs uppercase tracking-wider text-slate-500">
                  <th className="px-4 py-3 font-medium">Metric</th>
                  <th className="px-4 py-3 font-medium">Session A</th>
                  <th className="px-4 py-3 font-medium">Session B</th>
                  <th className="px-4 py-3 font-medium">B − A</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-white/5">
                <tr>
                  <td className="px-4 py-3 text-slate-400">Risk Level</td>
                  <td className="px-4 py-3">
                    <RiskLevelBadge risk={result.a.analysis.risk_level} />
                  </td>
                  <td className="px-4 py-3">
                    <RiskLevelBadge risk={result.b.analysis.risk_level} />
                  </td>
                  <td className="px-4 py-3 text-slate-500">—</td>
                </tr>
                {rows.map((row) => (
                  <tr key={row.label}>
                    <td className="px-4 py-3 text-slate-400">{row.label}</td>
                    <td className="px-4 py-3 font-medium text-slate-100">
                      {row.a}
                      {row.suffix}
                    </td>
                    <td className="px-4 py-3 font-medium text-slate-100">
                      {row.b}
                      {row.suffix}
                    </td>
                    <td className="px-4 py-3 font-medium">
                      <Delta row={row} />
                    </td>
                  </tr>
                ))}
                <tr>
                  <td className="px-4 py-3 text-slate-400">Risk factors</td>
                  <td className="px-4 py-3 text-slate-100">
                    {result.a.risk_factors.length}
                  </td>
                  <td className="px-4 py-3 text-slate-100">
                    {result.b.risk_factors.length}
                  </td>
                  <td className="px-4 py-3 text-slate-500">—</td>
                </tr>
              </tbody>
            </table>
            <p className="bg-white/[0.02] px-4 py-3 text-[11px] text-slate-600">
              Green = Session B is better on that metric. Educational analysis —
              not a manufacturer-certified diagnosis.
            </p>
          </div>
        )}
      </div>
    </main>
  )
}
