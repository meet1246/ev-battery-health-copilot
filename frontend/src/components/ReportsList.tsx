import type { ReportSummary } from '../types/reports'
import RiskLevelBadge from './RiskLevelBadge'

function formatDate(iso: string): string {
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? iso : d.toLocaleString()
}

export default function ReportsList({
  reports,
  selectedId,
  onOpen,
  onDelete,
}: {
  reports: ReportSummary[]
  selectedId: number | null
  onOpen: (id: number) => void
  onDelete: (id: number) => void
}) {
  if (reports.length === 0) {
    return (
      <div className="rounded-2xl border border-dashed border-white/10 bg-white/[0.02] p-8 text-center text-sm text-slate-400">
        No saved reports yet. Analyze a CSV on the dashboard and click "Save
        Report".
      </div>
    )
  }

  return (
    <div className="space-y-2">
      {reports.map((r) => (
        <div
          key={r.id}
          className={`flex items-start justify-between gap-3 rounded-2xl border p-4 transition ${
            selectedId === r.id
              ? 'border-electric-400/40 bg-electric-500/[0.06]'
              : 'border-white/10 bg-white/[0.03] hover:border-white/20'
          }`}
        >
          <button
            type="button"
            onClick={() => onOpen(r.id)}
            className="min-w-0 flex-1 text-left"
          >
            <div className="truncate text-sm font-semibold text-slate-100">
              {r.session_name}
            </div>
            <div className="mt-0.5 text-xs text-slate-500">
              {formatDate(r.created_at)} · {r.record_count} records
            </div>
            <div className="mt-2 flex flex-wrap items-center gap-2 text-xs text-slate-400">
              <span>
                Health{' '}
                <span className="font-semibold text-slate-200">
                  {r.battery_health_score}
                </span>
              </span>
              <RiskLevelBadge risk={r.risk_level} />
              <span>{r.estimated_degradation_percent}% degradation</span>
            </div>
          </button>
          <button
            type="button"
            onClick={() => onDelete(r.id)}
            aria-label={`Delete ${r.session_name}`}
            className="shrink-0 rounded-lg border border-white/10 px-2.5 py-1 text-xs text-slate-400 transition hover:border-rose-400/40 hover:text-rose-300"
          >
            Delete
          </button>
        </div>
      ))}
    </div>
  )
}
