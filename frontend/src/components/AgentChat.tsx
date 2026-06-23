import { useState } from 'react'

import { askQuestion, ApiError } from '../api/batteryApi'

const EXAMPLES = [
  'Why is my risk level what it is?',
  'What should I change first?',
  'Was fast charging a major issue?',
  'How can I improve the battery score?',
  'What does the degradation estimate mean?',
]

interface ChatMessage {
  role: 'user' | 'agent'
  text: string
  source?: string
}

export default function AgentChat({ hasAnalysis }: { hasAnalysis: boolean }) {
  const [messages, setMessages] = useState<ChatMessage[]>([])
  const [input, setInput] = useState('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  async function ask(question: string) {
    const q = question.trim()
    if (!q || loading) return

    setMessages((prev) => [...prev, { role: 'user', text: q }])
    setInput('')
    setError('')
    setLoading(true)
    try {
      const res = await askQuestion(q)
      if (res.success && res.answer) {
        const answer = res.answer
        const source = res.agent_source
        setMessages((prev) => [...prev, { role: 'agent', text: answer, source }])
      } else {
        setError(res.error ?? 'Could not answer that question.')
      }
    } catch (e) {
      setError(e instanceof ApiError ? e.message : 'Unexpected error.')
    } finally {
      setLoading(false)
    }
  }

  const disabled = !hasAnalysis || loading

  return (
    <div className="rounded-2xl border border-white/10 bg-white/[0.03] p-5">
      <h3 className="flex items-center gap-2 text-sm font-semibold text-slate-100">
        <span aria-hidden>💬</span> Ask the Agent
      </h3>
      <p className="mt-1 text-xs text-slate-500">
        Ask follow-up questions about the analyzed battery — answers are grounded
        in the latest analysis.
      </p>

      {!hasAnalysis && (
        <div className="mt-4 rounded-xl border border-white/10 bg-white/[0.02] p-4 text-sm text-slate-400">
          Upload and analyze a CSV first to ask questions.
        </div>
      )}

      {messages.length > 0 && (
        <div className="mt-4 space-y-3">
          {messages.map((m, i) => (
            <div
              key={i}
              className={m.role === 'user' ? 'flex justify-end' : 'flex justify-start'}
            >
              <div
                className={`max-w-[85%] rounded-2xl px-4 py-2 text-sm leading-relaxed ${
                  m.role === 'user'
                    ? 'bg-electric-500/15 text-electric-100'
                    : 'border border-white/10 bg-white/[0.04] text-slate-200'
                }`}
              >
                {m.text}
                {m.role === 'agent' && m.source && (
                  <span className="mt-1 block text-[10px] uppercase tracking-wide text-slate-500">
                    {m.source === 'openai' ? 'OpenAI' : 'Mock agent'}
                  </span>
                )}
              </div>
            </div>
          ))}
        </div>
      )}

      {loading && (
        <p className="mt-3 flex items-center text-xs text-slate-400">
          <span className="mr-2 inline-block h-3 w-3 animate-spin rounded-full border-2 border-electric-400 border-t-transparent" />
          Thinking…
        </p>
      )}

      {error && <p className="mt-3 text-sm text-rose-300">{error}</p>}

      {/* Example questions */}
      <div className="mt-4 flex flex-wrap gap-2">
        {EXAMPLES.map((ex) => (
          <button
            key={ex}
            type="button"
            onClick={() => ask(ex)}
            disabled={disabled}
            className="rounded-full border border-white/10 bg-white/5 px-3 py-1 text-xs text-slate-300 transition hover:border-white/20 hover:text-slate-100 disabled:cursor-not-allowed disabled:opacity-40"
          >
            {ex}
          </button>
        ))}
      </div>

      {/* Input */}
      <form
        className="mt-3 flex gap-2"
        onSubmit={(e) => {
          e.preventDefault()
          ask(input)
        }}
      >
        <input
          type="text"
          value={input}
          onChange={(e) => setInput(e.target.value)}
          maxLength={500}
          disabled={disabled}
          placeholder={
            hasAnalysis
              ? 'Ask a question about your battery…'
              : 'Analyze a CSV first…'
          }
          className="flex-1 rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm text-slate-100 placeholder:text-slate-600 focus:border-electric-400/50 focus:outline-none disabled:opacity-50"
        />
        <button
          type="submit"
          disabled={disabled || input.trim() === ''}
          className="rounded-lg bg-electric-500 px-4 py-2 text-sm font-semibold text-slate-950 transition hover:bg-electric-400 disabled:cursor-not-allowed disabled:opacity-50"
        >
          Ask
        </button>
      </form>
    </div>
  )
}
