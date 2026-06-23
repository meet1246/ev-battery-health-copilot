// Risk level → badge color mapping.
const RISK_STYLES: Record<string, string> = {
  Excellent: 'border-emerald-400/30 bg-emerald-400/10 text-emerald-300',
  Good: 'border-lime-400/30 bg-lime-400/10 text-lime-300',
  'Medium Risk': 'border-amber-400/30 bg-amber-400/10 text-amber-300',
  'High Risk': 'border-orange-400/30 bg-orange-400/10 text-orange-300',
  Critical: 'border-rose-500/30 bg-rose-500/10 text-rose-300',
}

export default function RiskLevelBadge({
  risk,
  size = 'md',
}: {
  risk: string
  size?: 'md' | 'lg'
}) {
  const color =
    RISK_STYLES[risk] ?? 'border-white/10 bg-white/5 text-slate-300'
  const sizeClass =
    size === 'lg' ? 'px-3 py-1 text-sm' : 'px-2.5 py-0.5 text-xs'

  return (
    <span
      className={`inline-flex items-center rounded-full border font-semibold ${sizeClass} ${color}`}
    >
      {risk}
    </span>
  )
}
