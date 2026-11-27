import { useMutation, useQuery } from '@tanstack/react-query'
import { useEffect, useRef, useState } from 'react'
import type { FormEvent, KeyboardEvent } from 'react'
import { Link, useLocation } from 'react-router-dom'
import { getCsrf, loadSession } from '../../api/auth'
import { readJson } from '../../api/http'
import { useConsultationCompany } from './company'
import mascot from './mascot.png'
import './Consultation.scss'

type Scope = 'public' | 'personal' | 'business'

interface Answer {
  kind: 'answer' | 'clarification' | 'insufficient_data' | 'out_of_scope'
  text: string
  topic?: string
  service?: string
  annual?: boolean
  plan?: string
  operation_id?: number
  sources: { id: string; version: string; title: string; url: string }[]
}

interface Turn {
  scope: Scope
  question: string
  answer: Answer
}

export default function Consultation() {
  const { pathname } = useLocation()
  const scope: Scope = pathname.startsWith('/profile') ? 'personal' : pathname.startsWith('/business') ? 'business' : 'public'
  const session = useQuery({
    queryKey: ['session'],
    queryFn: ({ signal }) => loadSession(signal),
    enabled: scope !== 'public',
    retry: false,
  })
  const company = useConsultationCompany(session.data?.id)
  return <Chat key={`${session.data?.id ?? 'guest'}:${company?.id ?? ''}`} scope={scope}
    company={scope === 'business' ? company : undefined} />
}

function Chat({ scope, company }: { scope: Scope; company?: { id: number; name: string } }) {
  const [mobile, setMobile] = useState(() => window.matchMedia('(width < 40rem)').matches)
  const [mode, setMode] = useState<'closed' | 'compact' | 'expanded'>('closed')
  const [question, setQuestion] = useState('')
  const [turns, setTurns] = useState<Turn[]>([])
  const launcher = useRef<HTMLButtonElement>(null)
  const input = useRef<HTMLTextAreaElement>(null)
  const conversation = useRef<HTMLDivElement>(null)

  const last = [...turns].reverse().find(turn => turn.scope === scope)?.answer
  const previousTopic = last?.topic && ['report', 'operations', 'invoices', 'points', 'benefits', 'calculator'].includes(last.topic)
    ? last.topic : undefined

  const mutation = useMutation({
    mutationFn: async (text: string) => {
      const { token } = await getCsrf()
      const response = await fetch('/api/consultation', {
        method: 'POST',
        credentials: 'same-origin',
        headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': token },
        body: JSON.stringify({ question: text, context: scope, company_id: company?.id, previous_topic: previousTopic, previous_service: previousTopic === 'calculator' ? last?.service : undefined, previous_annual: previousTopic === 'calculator' ? last?.annual : undefined, previous_plan: previousTopic === 'calculator' ? last?.plan : undefined }),
      })
      if (!response.ok) {
        throw new Error(response.status === 401
          ? 'Сессия истекла. Войдите снова.'
          : 'Не удалось получить ответ. Попробуйте ещё раз.')
      }
      return readJson<Answer>(response)
    },
    onSuccess: (answer, sentQuestion) => {
      setTurns(previous => [...previous, { question: sentQuestion, answer, scope }])
      setQuestion('')
    },
  })

  useEffect(() => {
    if (mode === 'compact') input.current?.focus()
  }, [mode])

  useEffect(() => {
    const log = conversation.current
    if (log) log.scrollTop = log.scrollHeight
  }, [turns, mode])

  useEffect(() => {
    const media = window.matchMedia('(width < 40rem)')
    function update() { setMobile(media.matches) }
    media.addEventListener('change', update)
    return () => media.removeEventListener('change', update)
  }, [])

  function keyboard(event: KeyboardEvent<HTMLElement>) {
    if (event.key === 'Escape') {
      event.preventDefault()
      close()
      return
    }
    if (!mobile || event.key !== 'Tab') return
    const focusable = Array.from(event.currentTarget.querySelectorAll<HTMLElement>('button:not([disabled]), a[href], textarea'))
      .filter(element => element.getClientRects().length > 0)
    const first = focusable[0]
    const last = focusable[focusable.length - 1]
    if (event.shiftKey ? document.activeElement === first : document.activeElement === last) {
      event.preventDefault()
      const next = event.shiftKey ? last : first
      next?.focus()
    }
  }

  function close() {
    setMode('closed')
    launcher.current?.focus()
  }

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const text = question.trim()
    if (text && !mutation.isPending) mutation.mutate(text)
  }

  return (
    <>
      <button ref={launcher} type="button" aria-label="Консультант" aria-expanded={mode !== 'closed'}
        aria-controls={mode === 'closed' ? undefined : 'consultation-chat'}
        className="consultation-launcher fixed bottom-5 right-5 z-40 grid size-14 place-items-center overflow-hidden rounded-full shadow-lg focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-post-blue"
        onClick={() => mode === 'closed' ? setMode('compact') : close()}>
        <img src={mascot} alt="" width={56} height={56} className="size-full object-cover" />
      </button>
      {mode !== 'closed' && (
        <section id="consultation-chat" role="dialog" aria-modal={mobile || undefined} aria-labelledby="consultation-title"
          className={`fixed inset-0 z-50 flex flex-col gap-3 border border-post-light-gray bg-post-white p-4 text-post-black shadow-xl sm:inset-auto sm:bottom-24 sm:right-5 sm:rounded-post-card ${mode === 'expanded' ? 'sm:h-[min(42rem,calc(100dvh-7rem))] sm:w-[min(42rem,calc(100vw-2.5rem))]' : 'sm:h-[min(32rem,calc(100dvh-7rem))] sm:w-96'}`}
          onKeyDown={keyboard}>
          <header className="flex flex-wrap items-center justify-between gap-2 border-b border-post-light-gray pb-2">
            <h2 id="consultation-title" className="flex items-center gap-2 font-bold">
              <img src={mascot} alt="" width={36} height={36} className="size-9 rounded-full object-cover" />
              Консультант
            </h2>
            <div className="flex gap-3">
              {mode === 'compact' && <button type="button" className="consultation-action hidden sm:inline"
                onClick={() => { setMode('expanded'); input.current?.focus() }}>Развернуть</button>}
              <button type="button" className="consultation-action" onClick={close}>Свернуть</button>
            </div>
          </header>
          <p className="text-sm text-post-gray-purple">
            {{ public: 'Условия и калькулятор', personal: 'Личный кабинет', business: 'Корпоративный кабинет' }[scope]}
            {company && ` · ${company.name}`}{!!last?.operation_id && ` · операция №${last.operation_id}`}
          </p>
          <div ref={conversation} role="log" aria-label="Диалог" aria-live="polite"
            className="min-h-0 flex-1 space-y-3 overflow-y-auto overscroll-contain">
            {turns.length === 0 && <p>Спросите об условиях подписки, отмене или расчёте выгоды.</p>}
            {turns.map(({ question, answer }, index) => (
              <div key={index} className="space-y-2">
                <p className="whitespace-pre-wrap break-words rounded-lg bg-post-cream p-2"><strong>Вы:</strong> {question}</p>
                <p className="whitespace-pre-wrap break-words rounded-lg bg-post-gray p-2">{answer.text}</p>
                {answer.sources.length > 0 && (
                  <ul>{answer.sources.map(source => (
                    <li key={source.id}><Link className="text-post-blue underline" to={source.url}>{source.title}</Link></li>
                  ))}</ul>
                )}
              </div>
            ))}
          </div>
          {mutation.isPending && <p role="status">Ищем ответ…</p>}
          {mutation.isError && <p role="alert">{mutation.error.message}</p>}
          <form onSubmit={submit} className="flex flex-col gap-2">
            <label htmlFor="consultation-question" className="text-sm font-medium">Ваш вопрос</label>
            <textarea ref={input} id="consultation-question" rows={2} maxLength={1000} value={question}
              readOnly={mutation.isPending} onChange={event => setQuestion(event.target.value)}
              className="rounded-lg border border-post-gray-purple p-2" />
            <button type="submit" disabled={!question.trim() || mutation.isPending}
              className="btn btn-blue self-end">Отправить</button>
          </form>
        </section>
      )}
    </>
  )
}
