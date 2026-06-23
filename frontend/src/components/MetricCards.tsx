import type { BatteryAnalysis } from '../types/analysis'

interface Metric {
  label: string
  value: number
  suffix?: string
}

export default function MetricCards({
  analysis,
}: {
  analysis: BatteryAnalysis
}) {
  const metrics: Metric[] = [
    { label: 'Avg Battery Temp', value: analysis.avg_battery_temp, suffix: '°C' },
    { label: 'Average SOC', value: analysis.avg_soc, suffix: '%' },
    { label: 'Fast Charging Events', value: analysis.fast_charging_events },
    { label: 'High Temp Events', value: analysis.high_temp_events },
    { label: 'Time Above 80%', value: analysis.time_above_80_percent, suffix: '%' },
    { label: 'Time Below 10%', value: analysis.time_below_10_percent, suffix: '%' },
    { label: 'Max Charging Power', value: analysis.max_charging_power, suffix: ' kW' },
    { label: 'Record Count', value: analysis.record_count },
  ]

  return (
    <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4">
      {metrics.map((m) => (
        <div
          key={m.label}
          className="rounded-2xl border border-white/10 bg-white/[0.03] p-4"
        >
          <p className="text-xs text-slate-500">{m.label}</p>
          <p className="mt-1.5 text-2xl font-semibold text-slate-100">
            {m.value}
            {m.suffix && (
              <span className="text-sm font-normal text-slate-500">
                {m.suffix}
              </span>
            )}
          </p>
        </div>
      ))}
    </div>
  )
}
