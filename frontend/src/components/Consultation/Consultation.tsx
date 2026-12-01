import { useMutation, useQuery } from '@tanstack/react-query'
import { useEffect, useRef, useState } from 'react'
import type { FormEvent, KeyboardEvent } from 'react'
import { Link, useLocation } from 'react-router-dom'
import { ArrowUpRight, Maximize2, Send, X } from 'lucide-react'
import { getCsrf, loadSession } from '../../api/auth'
import { readJson } from '../../api/http'
import { useConsultationCompany } from './company'
import consultantAvatar from './consultant-avatar.png'
import './Consultation.scss'

type Scope = 'public' | 'personal' | 'business'

interface Answer {
  kind: 'answer' | 'clarification' | 'insufficient_data' | 'out_of_scope'
  text: string
  topic?: string
  service?: string
  annual?: boolean
  plans?: string[]
  plan?: string
  operation_id?: number
  sources: { id: string; version: string; title: string; url: string }[]
}

interface Turn {
  scope: Scope
  question: string
  answer?: Answer
}

interface Submission {
  scope: Scope
  question: string
  draft?: string
}

const INTRO_BY_MODE = {
  default: {
    welcome: 'Привет! Я онлайн-консультант «Почта Премиум». Помогу выбрать тариф, рассчитать выгоду, настроить категории скидок или разобраться с семейным доступом. О чём подсказать?',
    suggestions: [
      'Какой тариф выбрать?',
      'Как работают категории скидок?',
      'Как отменить подписку?',
    ],
  },
  business: {
    welcome: 'Привет! Я онлайн-консультант «Почта Премиум» для бизнеса. Подскажу по тарифу «Бизнес», добавлению сотрудников, лимитам, счетам и закрывающим документам. С чего начнём?',
    suggestions: [
      'Что входит в тариф Бизнес?',
      'Как добавить сотрудников?',
      'Как получить счёт и акт?',
    ],
  },
} as const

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

  const intro = scope === 'business' ? INTRO_BY_MODE.business : INTRO_BY_MODE.default
  const last = [...turns].reverse().find(turn => turn.scope === scope && turn.answer)?.answer
  const previousTopic = last?.topic && ['price', 'report', 'operations', 'invoices', 'points', 'benefits', 'calculator'].includes(last.topic)
    ? last.topic : undefined

  const mutation = useMutation({
    mutationFn: async ({ question: sentQuestion, scope: sentScope }: Submission) => {
      const { token } = await getCsrf()
      const response = await fetch('/api/consultation', {
        method: 'POST',
        credentials: 'same-origin',
        headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': token },
        body: JSON.stringify({
          question: sentQuestion,
          context: sentScope,
          company_id: company?.id,
          previous_topic: previousTopic,
          previous_service: previousTopic === 'calculator' ? last?.service : undefined,
          previous_annual: previousTopic === 'price' || previousTopic === 'calculator' ? last?.annual : undefined,
          previous_plans: previousTopic === 'price' ? last?.plans : undefined,
          previous_plan: previousTopic === 'price' || previousTopic === 'calculator' ? last?.plan : undefined,
        }),
      })
      if (!response.ok) {
        throw new Error(response.status === 401
          ? 'Сессия истекла. Войдите снова.'
          : 'Не удалось получить ответ. Попробуйте ещё раз.')
      }
      return readJson<Answer>(response)
    },
    onSuccess: (answer, { question: sentQuestion, scope: sentScope }) => {
      setTurns(previous => [...previous.slice(0, -1), { question: sentQuestion, answer, scope: sentScope }])
    },
    onError: (_error, { draft }) => {
      setTurns(previous => previous.slice(0, -1))
      if (draft !== undefined) setQuestion(draft)
    },
  })

  useEffect(() => {
    if (mode === 'compact') input.current?.focus()
  }, [mode])

  useEffect(() => {
    const textarea = input.current
    if (!textarea || mode === 'closed') return
    textarea.style.height = 'auto'
    textarea.style.height = `${Math.min(textarea.scrollHeight, 140)}px`
  }, [question, mode])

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

  function send(raw: string, fromComposer = false) {
    const text = raw.trim()
    if (!text || mutation.isPending) return
    if (fromComposer) setQuestion('')
    setTurns(previous => [...previous, { question: text, scope }])
    mutation.mutate({ question: text, scope, draft: fromComposer ? raw : undefined })
  }

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    send(question, true)
  }

  function handleComposeKeyDown(event: KeyboardEvent<HTMLTextAreaElement>) {
    if (event.key === 'Enter' && !event.shiftKey && !event.nativeEvent.isComposing) {
      event.preventDefault()
      send(question, true)
    }
  }

  return (
    <>
      <button ref={launcher} type="button" aria-label="Консультант" aria-expanded={mode !== 'closed'}
        aria-controls={mode === 'closed' ? undefined : 'consultation-chat'}
        className="consultation-launcher fixed bottom-5 right-5 z-40 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-post-blue"
        onClick={() => mode === 'closed' ? setMode('compact') : close()}>
        <img src={consultantAvatar} alt="" width={56} height={56} />
      </button>
      {mode !== 'closed' && (
        <section id="consultation-chat" role="dialog" aria-modal={mobile || undefined} aria-labelledby="consultation-title"
          className={`consultation-panel${mode === 'expanded' ? ' consultation-panel--expanded' : ''}`}
          onKeyDown={keyboard}>
          <header className="consultation-header">
            <span className="consultation-avatar consultation-avatar--header">
              <img src={consultantAvatar} alt="" width={40} height={40} />
            </span>
            <div className="consultation-heading">
              <h2 id="consultation-title">Консультант</h2>
              <p>
                {{ public: 'Условия и калькулятор', personal: 'Личный кабинет', business: 'Корпоративный кабинет' }[scope]}
                {company && ` · ${company.name}`}{!!last?.operation_id && ` · операция №${last.operation_id}`}
              </p>
            </div>
            <div className="consultation-actions">
              {mode === 'compact' && <button type="button" className="consultation-action consultation-expand"
                aria-label="Развернуть" title="Развернуть"
                onClick={() => { setMode('expanded'); input.current?.focus() }}><Maximize2 size={18} aria-hidden="true" /></button>}
              <button type="button" className="consultation-action" aria-label="Свернуть" title="Свернуть" onClick={close}><X size={22} aria-hidden="true" /></button>
            </div>
          </header>
          <div ref={conversation} role="log" aria-label="Диалог" aria-live="polite"
            className="consultation-dialog">
            <div className="consultation-intro">
              <div className="consultation-reply">
                <span className="consultation-avatar consultation-avatar--reply">
                  <img src={consultantAvatar} alt="" width={32} height={32} />
                </span>
                <div className="consultation-message consultation-message--answer">
                  <p>{intro.welcome}</p>
                </div>
              </div>
              {turns.length === 0 && (
                <div className="consultation-suggestions" role="group" aria-label="Частые вопросы">
                  {intro.suggestions.map(suggestion => (
                    <button key={suggestion} type="button" className="consultation-chip"
                      disabled={mutation.isPending}
                      onClick={() => {
                        send(suggestion)
                        input.current?.focus()
                      }}>
                      {suggestion}
                    </button>
                  ))}
                </div>
              )}
            </div>
            {turns.map(({ question, answer }, index) => (
              <div key={index} className="consultation-turn">
                <p className="consultation-message consultation-message--user">{question}</p>
                {answer && (
                  <div className="consultation-reply">
                    <span className="consultation-avatar consultation-avatar--reply">
                      <img src={consultantAvatar} alt="" width={32} height={32} />
                    </span>
                    <div className="consultation-message consultation-message--answer">
                      <p>{answer.text}</p>
                      {answer.sources.length > 0 && (
                        <ul className="consultation-sources">{answer.sources.map(source => (
                          <li key={source.id}><Link to={source.url} onClick={close}>{source.title}<ArrowUpRight size={14} aria-hidden="true" /></Link></li>
                        ))}</ul>
                      )}
                    </div>
                  </div>
                )}
              </div>
            ))}
          </div>
          {mutation.isPending && <p className="consultation-status" role="status">Ищем ответ…</p>}
          {mutation.isError && <p className="consultation-status" role="alert">{mutation.error.message}</p>}
          <form onSubmit={submit} className="consultation-compose">
            <label htmlFor="consultation-question" className="sr-only">Ваш вопрос</label>
            <textarea ref={input} id="consultation-question" rows={1} maxLength={1000} value={question}
              readOnly={mutation.isPending} onChange={event => setQuestion(event.target.value)}
              onKeyDown={handleComposeKeyDown} placeholder="Напишите вопрос…" />
            <button type="submit" disabled={!question.trim() || mutation.isPending}
              className="consultation-send" aria-label="Отправить" title="Отправить"><Send size={19} aria-hidden="true" /></button>
          </form>
        </section>
      )}
    </>
  )
}
