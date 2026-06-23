import { useState, lazy, Suspense } from 'react'
import type { ReactNode } from 'react'
import { Link } from 'react-router-dom'

import { analyzeTelemetry, ApiError } from '../api/batteryApi'
import type { TelemetryRecord, ValidationError } from '../types/telemetry'
import type {
  BatteryAnalysis,
  RiskFactor,
  AgentReport as AgentReportType,
} from '../types/analysis'

import BackendStatus from '../components/BackendStatus'
import UploadBox, { type AnalyzeStatus } from '../components/UploadBox'
import LoadingState from '../components/LoadingState'
import HealthScoreCard from '../components/HealthScoreCard'
import MetricCards from '../components/MetricCards'
import RiskFactorsList from '../components/RiskFactorsList'
import AgentReport from '../components/AgentReport'
import AgentChat from '../components/AgentChat'
import SaveReportButton from '../components/SaveReportButton'

// Recharts is heavy, so the charts are code-split and loaded on demand.
const BatteryCharts = lazy(() => import('../components/BatteryCharts'))

interface AnalysisResult {
  records: TelemetryRecord[]
  analysis: BatteryAnalysis
  riskFactors: RiskFactor[]
  agentReport: AgentReportType | null
  agentSource: string
}

export default function Dashboard() {
  const [file, setFile] = useState<File | null>(null)
  const [fileName, setFileName] = useState('')
  const [status, setStatus] = useState<AnalyzeStatus>('idle')
  const [result, setResult] = useState<AnalysisResult | null>(null)
  const [validationErrors, setValidationErrors] = useState<ValidationError[]>([])
  const [errorMessage, setErrorMessage] = useState('')

  function handleSelectFile(f: File) {
    setResult(null)
    setValidationErrors([])

    // Frontend validation: only accept .csv files.
    if (!f.name.toLowerCase().endsWith('.csv')) {
      setFile(null)
      setFileName('')
      setStatus('error')
      setErrorMessage(
        `Unsupported file type "${f.name}". Please upload a .csv file.`,
      )
      return
    }

    setFile(f)
    setFileName(f.name)
    setStatus('idle')
    setErrorMessage('')
  }

  async function handleAnalyze() {
    if (!file) return
    setStatus('loading')
    setResult(null)
    setValidationErrors([])
    setErrorMessage('')
    try {
      const res = await analyzeTelemetry(file)
      if (res.success && res.analysis && res.records) {
        setResult({
          records: res.records,
          analysis: res.analysis,
          riskFactors: res.risk_factors ?? [],
          agentReport: res.agent_report ?? null,
          agentSource: res.agent_source ?? 'mock',
        })
        setStatus('success')
      } else {
        setValidationErrors(res.validation_errors ?? [])
        setStatus('invalid')
      }
    } catch (e) {
      setErrorMessage(
        e instanceof ApiError ? e.message : 'Unexpected error during analysis',
      )
      setStatus('error')
    }
  }

  return (
    <main className="relative min-h-screen bg-slate-950 text-slate-100">
      {/* Ambient gradient backdrop */}
      <div className="pointer-events-none fixed inset-0 -z-10 overflow-hidden">
        <div className="absolute -top-40 left-1/2 h-[40rem] w-[40rem] -translate-x-1/2 rounded-full bg-electric-500/20 blur-3xl" />
        <div className="absolute bottom-0 right-0 h-[30rem] w-[30rem] rounded-full bg-emerald-500/10 blur-3xl" />
      </div>

      <div className="mx-auto flex min-h-screen max-w-6xl flex-col px-4 py-8 sm:px-6 sm:py-10">
        {/* Header */}
        <header className="flex flex-col gap-6 sm:flex-row sm:items-start sm:justify-between">
          <div className="space-y-3">
            <div className="inline-flex items-center gap-2 rounded-full border border-white/10 bg-white/5 px-3 py-1 text-xs font-medium uppercase tracking-wider text-electric-400">
              <span aria-hidden>🔋</span> EV Telemetry Analytics
            </div>
            <h1 className="text-4xl font-semibold tracking-tight sm:text-5xl">
              EV Battery Health Copilot
            </h1>
            <p className="max-w-2xl text-base text-slate-400">
              AI-powered EV battery telemetry analysis using Go, React, and LLMs.
              Upload a CSV to compute battery health, risk factors, and a
              plain-language report.
            </p>
          </div>
          <div className="flex flex-col items-start gap-3 sm:items-end">
            <div className="flex gap-2">
              <Link
                to="/compare"
                className="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm text-slate-300 transition hover:border-white/20 hover:text-slate-100"
              >
                Compare →
              </Link>
              <Link
                to="/reports"
                className="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm text-slate-300 transition hover:border-white/20 hover:text-slate-100"
              >
                Saved reports →
              </Link>
            </div>
            <BackendStatus />
          </div>
        </header>

        {/* Upload */}
        <div className="mt-10">
          <UploadBox
            fileName={fileName}
            status={status}
            recordCount={result?.records.length ?? 0}
            validationErrors={validationErrors}
            errorMessage={errorMessage}
            onSelectFile={handleSelectFile}
            onAnalyze={handleAnalyze}
          />
        </div>

        {/* Results */}
        <div className="mt-8 flex-1">
          {status === 'loading' && <LoadingState />}

          {status === 'success' && result && (
            <div className="space-y-8">
              <div className="flex justify-end">
                <button
                  type="button"
                  onClick={async () => {
                    const { exportReportPdf } = await import('../utils/pdf')
                    exportReportPdf({
                      analysis: result.analysis,
                      riskFactors: result.riskFactors,
                      agentReport: result.agentReport,
                    })
                  }}
                  className="rounded-lg border border-white/10 bg-white/5 px-3 py-1.5 text-sm text-slate-200 transition hover:border-white/20 hover:text-slate-100"
                >
                  ⬇ Download PDF
                </button>
              </div>

              <section>
                <SectionTitle>Score summary</SectionTitle>
                <HealthScoreCard analysis={result.analysis} />
              </section>

              <section>
                <SectionTitle>Metrics</SectionTitle>
                <MetricCards analysis={result.analysis} />
              </section>

              <section>
                <SectionTitle>Charts</SectionTitle>
                <Suspense
                  fallback={
                    <div className="rounded-2xl border border-white/10 bg-white/[0.02] p-8 text-center text-xs text-slate-500">
                      Loading charts…
                    </div>
                  }
                >
                  <BatteryCharts
                    records={result.records}
                    analysis={result.analysis}
                  />
                </Suspense>
              </section>

              <section>
                <SectionTitle>Risk factors</SectionTitle>
                <RiskFactorsList factors={result.riskFactors} />
              </section>

              {result.agentReport && (
                <section>
                  <SectionTitle>AI report</SectionTitle>
                  <AgentReport
                    report={result.agentReport}
                    source={result.agentSource}
                  />
                </section>
              )}

              <section>
                <SectionTitle>Save</SectionTitle>
                <SaveReportButton />
              </section>
            </div>
          )}

          {status !== 'loading' && status !== 'success' && <EmptyState />}
        </div>

        {/* Ask-the-agent chat (grounded in the latest analysis) */}
        <div className="mt-8">
          <AgentChat hasAnalysis={status === 'success' && result !== null} />
        </div>

        <footer className="mt-12 border-t border-white/10 pt-6 text-xs text-slate-600">
          Phase 7 · Ask the Agent — follow-up Q&A grounded in the latest analysis.
        </footer>
      </div>
    </main>
  )
}

function SectionTitle({ children }: { children: ReactNode }) {
  return (
    <h2 className="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500">
      {children}
    </h2>
  )
}

function EmptyState() {
  return (
    <div className="flex flex-col items-center justify-center gap-3 rounded-2xl border border-dashed border-white/10 bg-white/[0.02] p-16 text-center">
      <div className="text-3xl" aria-hidden>
        📊
      </div>
      <p className="text-sm font-medium text-slate-300">No analysis yet</p>
      <p className="max-w-sm text-xs leading-relaxed text-slate-500">
        Upload an EV battery telemetry CSV and click "Analyze Battery Data" to see
        the health score, metrics, charts, risk factors, and the AI report.
      </p>
    </div>
  )
}
