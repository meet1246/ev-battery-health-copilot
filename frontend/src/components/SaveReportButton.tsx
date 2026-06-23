import { useState } from 'react'

import { saveReport } from '../api/reportsApi'
import { ApiError } from '../api/batteryApi'

type Status = 'idle' | 'saving' | 'saved' | 'error'

export default function SaveReportButton() {
  const [name, setName] = useState('')
  const [status, setStatus] = useState<Status>('idle')
  const [message, setMessage] = useState('')

  async function save() {
    if (status === 'saving') return
    setStatus('saving')
    setMessage('')
    try {
      const res = await saveReport(name.trim())
      if (res.success) {
        setStatus('saved')
        setMessage(`Saved as report #${res.report_id}. View it on the Saved Reports page.`)
        setName('')
      } else {
        setStatus('error')
        setMessage(res.error ?? 'Could not save report.')
      }
    } catch (e) {
      setStatus('error')
      setMessage(e instanceof ApiError ? e.message : 'Unexpected error while saving.')
    }
  }

  return (
    <div className="rounded-2xl border border-white/10 bg-white/[0.03] p-5">
      <h3 className="text-sm font-semibold text-slate-100">Save this analysis</h3>
      <p className="mt-1 text-xs text-slate-500">
        Store this report so you can revisit it on the Saved Reports page.
      </p>

      <form
        className="mt-3 flex flex-col gap-2 sm:flex-row"
        onSubmit={(e) => {
          e.preventDefault()
          save()
        }}
      >
        <input
          type="text"
          value={name}
          onChange={(e) => setName(e.target.value)}
          maxLength={120}
          placeholder="Session name (e.g. June Fast Charging Session)"
          className="flex-1 rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm text-slate-100 placeholder:text-slate-600 focus:border-electric-400/50 focus:outline-none"
        />
        <button
          type="submit"
          disabled={status === 'saving'}
          className="rounded-lg bg-electric-500 px-4 py-2 text-sm font-semibold text-slate-950 transition hover:bg-electric-400 disabled:cursor-not-allowed disabled:opacity-50"
        >
          {status === 'saving' ? 'Saving…' : 'Save Report'}
        </button>
      </form>

      {message && (
        <p
          className={`mt-3 text-sm ${
            status === 'error' ? 'text-rose-300' : 'text-emerald-300'
          }`}
        >
          {message}
        </p>
      )}
    </div>
  )
}
