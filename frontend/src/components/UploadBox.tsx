import { useRef, useState } from 'react'

import type { ValidationError } from '../types/telemetry'

export type AnalyzeStatus = 'idle' | 'loading' | 'success' | 'invalid' | 'error'

interface UploadBoxProps {
  fileName: string
  status: AnalyzeStatus
  recordCount: number
  validationErrors: ValidationError[]
  errorMessage: string
  onSelectFile: (file: File) => void
  onAnalyze: () => void
}

export default function UploadBox({
  fileName,
  status,
  recordCount,
  validationErrors,
  errorMessage,
  onSelectFile,
  onAnalyze,
}: UploadBoxProps) {
  const inputRef = useRef<HTMLInputElement>(null)
  const [dragging, setDragging] = useState(false)

  const busy = status === 'loading'
  const hasFile = fileName !== ''

  return (
    <section className="rounded-2xl border border-white/10 bg-white/[0.03] p-6">
      <div className="flex items-center justify-between gap-4">
        <div>
          <h2 className="text-lg font-semibold text-slate-100">
            Upload telemetry
          </h2>
          <p className="text-sm text-slate-400">
            Upload an EV battery CSV to validate, parse, and analyze it.
          </p>
        </div>
        <span className="rounded-full bg-electric-500/10 px-3 py-1 text-xs font-medium text-electric-400">
          .csv
        </span>
      </div>

      {/* Select / drop area */}
      <div
        role="button"
        tabIndex={0}
        onClick={() => inputRef.current?.click()}
        onKeyDown={(e) => {
          if (e.key === 'Enter' || e.key === ' ') {
            e.preventDefault()
            inputRef.current?.click()
          }
        }}
        onDragOver={(e) => {
          e.preventDefault()
          setDragging(true)
        }}
        onDragLeave={() => setDragging(false)}
        onDrop={(e) => {
          e.preventDefault()
          setDragging(false)
          const f = e.dataTransfer.files?.[0]
          if (f) onSelectFile(f)
        }}
        className={`mt-5 flex cursor-pointer flex-col items-center justify-center gap-2 rounded-xl border-2 border-dashed px-6 py-8 text-center transition ${
          dragging
            ? 'border-electric-400 bg-electric-500/5'
            : 'border-white/15 hover:border-white/30'
        } ${busy ? 'pointer-events-none opacity-60' : ''}`}
      >
        <input
          ref={inputRef}
          type="file"
          accept=".csv,text/csv"
          className="hidden"
          onChange={(e) => {
            const f = e.target.files?.[0]
            if (f) onSelectFile(f)
          }}
        />
        <div className="text-2xl" aria-hidden>
          📄
        </div>
        {hasFile ? (
          <p className="text-sm font-medium text-slate-200">{fileName}</p>
        ) : (
          <p className="text-sm font-medium text-slate-200">
            Drop a CSV here or <span className="text-electric-400">browse</span>
          </p>
        )}
        <p className="max-w-md text-xs leading-relaxed text-slate-500">
          timestamp, soc, battery_temp, voltage, current, charging_power,
          outside_temp, mileage, charger_type
        </p>
      </div>

      {/* Action row */}
      <div className="mt-4 flex items-center justify-between gap-3">
        <div className="text-xs">
          {status === 'success' && (
            <span className="text-emerald-300">
              ✓ {recordCount} records analyzed
            </span>
          )}
          {status === 'invalid' && (
            <span className="text-rose-300">Validation failed — see below</span>
          )}
        </div>
        <button
          type="button"
          onClick={onAnalyze}
          disabled={!hasFile || busy}
          className="inline-flex items-center gap-2 rounded-lg bg-electric-500 px-4 py-2 text-sm font-semibold text-slate-950 transition hover:bg-electric-400 disabled:cursor-not-allowed disabled:opacity-50"
        >
          {busy && (
            <span className="h-3 w-3 animate-spin rounded-full border-2 border-slate-950/70 border-t-transparent" />
          )}
          {busy ? 'Analyzing…' : 'Analyze Battery Data'}
        </button>
      </div>

      {/* Row-level validation failures */}
      {status === 'invalid' && validationErrors.length > 0 && (
        <div className="mt-4 rounded-xl border border-rose-400/20 bg-rose-400/5 p-4">
          <p className="text-sm font-medium text-rose-200">
            {validationErrors.length} validation issue
            {validationErrors.length === 1 ? '' : 's'} — no records imported.
          </p>
          <ul className="mt-3 max-h-48 space-y-1 overflow-y-auto pr-2 text-xs">
            {validationErrors.map((ve, i) => (
              <li key={i} className="flex items-baseline gap-2 text-slate-300">
                <span className="shrink-0 rounded bg-white/5 px-1.5 py-0.5 font-mono text-[10px] text-slate-400">
                  row {ve.row}
                </span>
                <span className="font-medium text-rose-300">{ve.field}</span>
                <span className="text-slate-400">{ve.message}</span>
              </li>
            ))}
          </ul>
        </div>
      )}

      {/* Connectivity / structural error */}
      {status === 'error' && (
        <div className="mt-4 rounded-xl border border-rose-400/20 bg-rose-400/5 p-4">
          <p className="text-sm font-medium text-rose-200">{errorMessage}</p>
        </div>
      )}
    </section>
  )
}
