import type { BatteryAnalysis } from '../types/analysis'
import RiskLevelBadge from './RiskLevelBadge'

// Health score → accent color (text + progress bar).
function scoreColors(score: number): { text: string; bar: string } {
  if (score >= 90) return { text: 'text-emerald-300', bar: 'bg-emerald-400' }
  if (score >= 75) return { text: 'text-lime-300', bar: 'bg-lime-400' }
  if (score >= 60) return { text: 'text-amber-300', bar: 'bg-amber-400' }
  if (score >= 40) return { text: 'text-orange-300', bar: 'bg-orange-400' }
  return { text: 'text-rose-300', bar: 'bg-rose-500' }
}

function StatCard({
  label,
  children,
}: {
  label: string
  children: React.ReactNode
}) {
  return (
    <div className="flex flex-col justify-between rounded-2xl border border-white/10 bg-white/[0.03] p-5">
      <p className="text-xs font-medium uppercase tracking-wider text-slate-500">
        {label}
      </p>
      <div className="mt-3">{children}</div>
    </div>
  )
}

export default function HealthScoreCard({
  analysis,
}: {
  analysis: BatteryAnalysis
}) {
  const colors = scoreColors(analysis.battery_health_score)

  return (
    <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
      {/* Hero: battery health score */}
      <div className="rounded-2xl border border-white/10 bg-gradient-to-br from-white/[0.06] to-white/[0.02] p-5 sm:col-span-2 lg:col-span-1">
        <p className="text-xs font-medium uppercase tracking-wider text-slate-500">
          Battery Health Score
        </p>
        <div className="mt-2 flex items-end gap-1.5">
          <span className={`text-5xl font-bold leading-none ${colors.text}`}>
            {analysis.battery_health_score}
          </span>
          <span className="mb-1 text-sm text-slate-500">/ 100</span>
        </div>
        <div className="mt-4 h-1.5 w-full overflow-hidden rounded-full bg-white/10">
          <div
            className={`h-full rounded-full ${colors.bar}`}
            style={{ width: `${analysis.battery_health_score}%` }}
          />
        </div>
      </div>

      <StatCard label="Risk Level">
        <RiskLevelBadge risk={analysis.risk_level} size="lg" />
      </StatCard>

      <StatCard label="Estimated Degradation">
        <span className="text-3xl font-semibold text-slate-100">
          {analysis.estimated_degradation_percent}
          <span className="text-base font-normal text-slate-500">%</span>
        </span>
      </StatCard>

      <StatCard label="Max Battery Temp">
        <span className="text-3xl font-semibold text-slate-100">
          {analysis.max_battery_temp}
          <span className="text-base font-normal text-slate-500">°C</span>
        </span>
      </StatCard>
    </div>
  )
}
