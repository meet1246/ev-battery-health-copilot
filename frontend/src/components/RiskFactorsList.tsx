import type { RiskFactor } from '../types/analysis'

// Badge styling per severity level.
const SEVERITY_STYLES: Record<string, string> = {
  Low: 'border-emerald-400/20 bg-emerald-400/10 text-emerald-300',
  Medium: 'border-amber-400/20 bg-amber-400/10 text-amber-300',
  High: 'border-orange-400/20 bg-orange-400/10 text-orange-300',
  Critical: 'border-rose-500/20 bg-rose-500/10 text-rose-300',
}

export default function RiskFactorsList({
  factors,
}: {
  factors: RiskFactor[]
}) {
  // Positive empty state when no risk factors were detected.
  if (factors.length === 0) {
    return (
      <div className="mt-6 rounded-2xl border border-emerald-400/20 bg-emerald-400/5 p-6 text-center">
        <div className="text-2xl" aria-hidden>
          ✅
        </div>
        <p className="mt-2 text-sm font-medium text-emerald-200">
          No risk factors detected
        </p>
        <p className="text-xs text-slate-400">
          This dataset shows a healthy battery usage pattern.
        </p>
      </div>
    )
  }

  return (
    <div className="mt-6">
      <h3 className="text-xs font-medium uppercase tracking-wider text-slate-500">
        Risk factors ({factors.length})
      </h3>
      <div className="mt-3 space-y-3">
        {factors.map((f, i) => (
          <article
            key={`${f.title}-${i}`}
            className="rounded-2xl border border-white/10 bg-white/[0.03] p-4"
          >
            <div className="flex items-start justify-between gap-3">
              <div>
                <h4 className="text-sm font-semibold text-slate-100">
                  {f.title}
                </h4>
                <p className="mt-0.5 text-[11px] uppercase tracking-wide text-slate-500">
                  {f.category}
                </p>
              </div>
              <span
                className={`shrink-0 rounded-full border px-2.5 py-0.5 text-[10px] font-semibold uppercase tracking-wide ${
                  SEVERITY_STYLES[f.severity] ??
                  'border-white/10 bg-white/5 text-slate-300'
                }`}
              >
                {f.severity}
              </span>
            </div>
            <p className="mt-3 text-xs leading-relaxed text-slate-300">
              <span className="text-slate-500">Evidence: </span>
              {f.evidence}
            </p>
            <p className="mt-1.5 text-xs leading-relaxed text-slate-300">
              <span className="text-slate-500">Recommendation: </span>
              {f.recommendation}
            </p>
          </article>
        ))}
      </div>
    </div>
  )
}
