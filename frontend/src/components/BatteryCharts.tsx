import type { ReactElement } from 'react'
import {
  ResponsiveContainer,
  LineChart,
  Line,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  BarChart,
  Bar,
  Cell,
} from 'recharts'

import type { TelemetryRecord } from '../types/telemetry'
import type { BatteryAnalysis } from '../types/analysis'

// Extract HH:MM from an ISO timestamp without timezone shifting.
function toTimeLabel(timestamp: string): string {
  return timestamp.length >= 16 ? timestamp.slice(11, 16) : timestamp
}

const AXIS = { stroke: '#475569', fontSize: 11 }
const GRID = '#1e293b'
const TOOLTIP = {
  contentStyle: {
    background: '#0f172a',
    border: '1px solid #334155',
    borderRadius: 8,
    fontSize: 12,
  },
  labelStyle: { color: '#94a3b8' },
}
const MARGIN = { top: 8, right: 16, bottom: 0, left: 4 }

function ChartCard({
  title,
  children,
}: {
  title: string
  children: ReactElement
}) {
  return (
    <div className="rounded-2xl border border-white/10 bg-white/[0.03] p-4">
      <h4 className="text-sm font-semibold text-slate-200">{title}</h4>
      <div className="mt-3 h-52 w-full">
        <ResponsiveContainer width="100%" height="100%">
          {children}
        </ResponsiveContainer>
      </div>
    </div>
  )
}

export default function BatteryCharts({
  records,
  analysis,
}: {
  records: TelemetryRecord[]
  analysis: BatteryAnalysis
}) {
  const series = records.map((r) => ({
    time: toTimeLabel(r.timestamp),
    soc: r.soc,
    temp: r.battery_temp,
    power: r.charging_power,
  }))

  const stress = [
    { name: 'Thermal', value: analysis.thermal_stress_score, color: '#fb923c' },
    { name: 'Charging', value: analysis.charging_stress_score, color: '#38bdf8' },
    { name: 'SOC', value: analysis.soc_stress_score, color: '#a78bfa' },
  ]

  return (
    <div className="grid gap-3 lg:grid-cols-2">
      <ChartCard title="State of charge over time">
        <LineChart data={series} margin={MARGIN}>
          <CartesianGrid strokeDasharray="3 3" stroke={GRID} />
          <XAxis dataKey="time" tick={AXIS} tickLine={false} minTickGap={44} />
          <YAxis domain={[0, 100]} tick={AXIS} tickLine={false} width={36} />
          <Tooltip {...TOOLTIP} />
          <Line type="monotone" dataKey="soc" name="SOC %" stroke="#22d3ee" dot={false} strokeWidth={2} isAnimationActive={false} />
        </LineChart>
      </ChartCard>

      <ChartCard title="Battery temperature over time">
        <LineChart data={series} margin={MARGIN}>
          <CartesianGrid strokeDasharray="3 3" stroke={GRID} />
          <XAxis dataKey="time" tick={AXIS} tickLine={false} minTickGap={44} />
          <YAxis tick={AXIS} tickLine={false} width={36} />
          <Tooltip {...TOOLTIP} />
          <Line type="monotone" dataKey="temp" name="Battery °C" stroke="#fb923c" dot={false} strokeWidth={2} isAnimationActive={false} />
        </LineChart>
      </ChartCard>

      <ChartCard title="Charging power over time">
        <LineChart data={series} margin={MARGIN}>
          <CartesianGrid strokeDasharray="3 3" stroke={GRID} />
          <XAxis dataKey="time" tick={AXIS} tickLine={false} minTickGap={44} />
          <YAxis tick={AXIS} tickLine={false} width={44} />
          <Tooltip {...TOOLTIP} />
          <Line type="monotone" dataKey="power" name="kW" stroke="#34d399" dot={false} strokeWidth={2} isAnimationActive={false} />
        </LineChart>
      </ChartCard>

      <ChartCard title="Stress score breakdown">
        <BarChart data={stress} margin={MARGIN}>
          <CartesianGrid strokeDasharray="3 3" stroke={GRID} vertical={false} />
          <XAxis dataKey="name" tick={AXIS} tickLine={false} />
          <YAxis domain={[0, 100]} tick={AXIS} tickLine={false} width={40} />
          <Tooltip {...TOOLTIP} cursor={{ fill: 'rgba(255,255,255,0.04)' }} />
          <Bar dataKey="value" name="Stress" radius={[4, 4, 0, 0]} isAnimationActive={false}>
            {stress.map((s) => (
              <Cell key={s.name} fill={s.color} />
            ))}
          </Bar>
        </BarChart>
      </ChartCard>
    </div>
  )
}
