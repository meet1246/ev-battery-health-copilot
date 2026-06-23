export default function LoadingState({
  label = 'Analyzing telemetry…',
}: {
  label?: string
}) {
  return (
    <div className="flex flex-col items-center justify-center gap-4 rounded-2xl border border-white/10 bg-white/[0.02] p-16 text-center">
      <span className="h-9 w-9 animate-spin rounded-full border-2 border-electric-400 border-t-transparent" />
      <div>
        <p className="text-sm font-medium text-slate-300">{label}</p>
        <p className="mt-1 text-xs text-slate-500">
          Parsing, scoring, and generating the report.
        </p>
      </div>
    </div>
  )
}
