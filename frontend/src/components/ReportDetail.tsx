import type { ReactNode } from 'react'

import type { SavedReport } from '../types/reports'
import HealthScoreCard from './HealthScoreCard'
import MetricCards from './MetricCards'
import RiskFactorsList from './RiskFactorsList'
import AgentReport from './AgentReport'

function formatDate(iso: string): string {
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? iso : d.toLocaleString()
}

function SectionTitle({ children }: { children: ReactNode }) {
  return (
    <h3 className="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500">
      {children}
    </h3>
  )
}

export default function ReportDetail({ report }: { report: SavedReport }) {
  return (
    <div className="space-y-6">
      <div className="flex items-start justify-between gap-3">
        <div>
          <h2 className="text-xl font-semibold text-slate-100">
            {report.session_name}
          </h2>
          <p className="text-xs text-slate-500">
            Saved {formatDate(report.created_at)} · {report.record_count} records
          </p>
        </div>
        <button
          type="button"
          onClick={async () => {
            const { exportReportPdf } = await import('../utils/pdf')
            exportReportPdf({
              sessionName: report.session_name,
              createdAt: report.created_at,
              analysis: report.analysis,
              riskFactors: report.risk_factors,
              agentReport: report.agent_report,
            })
          }}
          className="shrink-0 rounded-lg border border-white/10 bg-white/5 px-3 py-1.5 text-sm text-slate-200 transition hover:border-white/20 hover:text-slate-100"
        >
          ⬇ Download PDF
        </button>
      </div>

      <section>
        <SectionTitle>Score summary</SectionTitle>
        <HealthScoreCard analysis={report.analysis} />
      </section>

      <section>
        <SectionTitle>Metrics</SectionTitle>
        <MetricCards analysis={report.analysis} />
      </section>

      <section>
        <SectionTitle>Risk factors</SectionTitle>
        <RiskFactorsList factors={report.risk_factors} />
      </section>

      <section>
        <SectionTitle>AI report</SectionTitle>
        <AgentReport report={report.agent_report} />
      </section>
    </div>
  )
}
