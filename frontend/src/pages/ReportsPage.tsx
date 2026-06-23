import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'

import { listReports, getReport, deleteReport } from '../api/reportsApi'
import type { ReportSummary, SavedReport } from '../types/reports'
import ReportsList from '../components/ReportsList'
import ReportDetail from '../components/ReportDetail'

export default function ReportsPage() {
  const [reports, setReports] = useState<ReportSummary[]>([])
  const [selected, setSelected] = useState<SavedReport | null>(null)
  const [loading, setLoading] = useState(true)
  const [working, setWorking] = useState(false)
  const [error, setError] = useState('')

  async function refresh() {
    setLoading(true)
    setError('')
    try {
      setReports(await listReports())
    } catch {
      setError('Could not load reports. Is the backend running on port 8080?')
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    refresh()
  }, [])

  async function open(id: number) {
    setError('')
    setWorking(true)
    try {
      setSelected(await getReport(id))
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Could not open that report.')
    } finally {
      setWorking(false)
    }
  }

  async function remove(id: number) {
    setError('')
    setWorking(true)
    try {
      await deleteReport(id)
      if (selected?.id === id) setSelected(null)
      await refresh()
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Could not delete that report.')
    } finally {
      setWorking(false)
    }
  }

  return (
    <main className="relative min-h-screen bg-slate-950 text-slate-100">
      <div className="pointer-events-none fixed inset-0 -z-10 overflow-hidden">
        <div className="absolute -top-40 left-1/2 h-[40rem] w-[40rem] -translate-x-1/2 rounded-full bg-electric-500/20 blur-3xl" />
      </div>

      <div className="mx-auto max-w-6xl px-4 py-8 sm:px-6 sm:py-10">
        <header className="flex items-center justify-between gap-4">
          <div>
            <h1 className="text-3xl font-semibold tracking-tight sm:text-4xl">
              Saved Reports
            </h1>
            <p className="mt-1 text-sm text-slate-400">
              Open or delete previously saved battery analyses.
            </p>
          </div>
          <Link
            to="/"
            className="shrink-0 rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm text-slate-300 transition hover:border-white/20 hover:text-slate-100"
          >
            ← Dashboard
          </Link>
        </header>

        {error && (
          <p className="mt-6 rounded-xl border border-rose-400/20 bg-rose-400/5 p-4 text-sm text-rose-300">
            {error}
          </p>
        )}

        <div className="mt-8 grid gap-6 lg:grid-cols-[minmax(0,22rem)_1fr]">
          <div>
            <h2 className="mb-3 flex items-center gap-2 text-xs font-medium uppercase tracking-wider text-slate-500">
              All reports
              {working && (
                <span className="inline-block h-3 w-3 animate-spin rounded-full border-2 border-electric-400 border-t-transparent" />
              )}
            </h2>
            {loading ? (
              <p className="text-sm text-slate-500">Loading…</p>
            ) : (
              <ReportsList
                reports={reports}
                selectedId={selected?.id ?? null}
                onOpen={open}
                onDelete={remove}
              />
            )}
          </div>

          <div>
            {selected ? (
              <ReportDetail report={selected} />
            ) : (
              <div className="flex h-full min-h-[16rem] items-center justify-center rounded-2xl border border-dashed border-white/10 bg-white/[0.02] p-8 text-center text-sm text-slate-500">
                Select a report to view its full analysis.
              </div>
            )}
          </div>
        </div>
      </div>
    </main>
  )
}
