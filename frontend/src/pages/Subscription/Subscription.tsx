import { useRef, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link } from 'react-router-dom'

interface Benefit {
  id: number
  name: string
  details: { monthly_limit: number; extra_days?: number; percent?: number }
  exclusions: string
  is_assumption: boolean
}

interface Plan {
  code: string
  name: string
  price_minor: number
  terms_version: string
  trial_days: number
  pause_max_days: number
  pause_window_months: number
  cancellation: string
  is_assumption: boolean
  bonuses: Benefit[]
}

interface Subscription {
  status: string
  access_until: string | null
  pause_until: string | null
  available_actions: string[]
}

const statuses: Record<string, string> = {
  pending: 'РћР¶РёРґР°РµС‚ РѕРїР»Р°С‚С‹', trial: 'РџСЂРѕР±РЅС‹Р№ РїРµСЂРёРѕРґ', active: 'Р”РµР№СЃС‚РІСѓРµС‚',
  paused: 'РќР° РїР°СѓР·Рµ', cancelled: 'РћС‚РјРµРЅРµРЅР°', expired: 'Р—Р°РІРµСЂС€РµРЅР°',
}

async function load<T>(path: string, signal: AbortSignal, optional = false): Promise<T | null> {
  const response = await fetch('/api/' + path, { signal })
  if (response.status === 404 && optional) return null
  if (!response.ok) throw new Error(response.status === 401 ? 'Р’РѕР№РґРёС‚Рµ РІ Р°РєРєР°СѓРЅС‚, С‡С‚РѕР±С‹ СѓРїСЂР°РІР»СЏС‚СЊ РїРѕРґРїРёСЃРєРѕР№.' : 'РќРµ СѓРґР°Р»РѕСЃСЊ Р·Р°РіСЂСѓР·РёС‚СЊ РґР°РЅРЅС‹Рµ РїРѕРґРїРёСЃРєРё.')
  return response.json() as Promise<T>
}

interface Command { path: string; body?: object; key?: string }
async function submit({ path, body, key }: Command) {
  const csrf = await fetch('/api/auth/csrf')
  if (!csrf.ok) throw new Error('РќРµ СѓРґР°Р»РѕСЃСЊ РїРѕРґС‚РІРµСЂРґРёС‚СЊ СЃРµСЃСЃРёСЋ.')
  const { token } = await csrf.json() as { token: string }
  const response = await fetch('/api/subscription' + path, {
    method: 'POST',
    headers: { 'X-CSRF-Token': token, ...(body && { 'Content-Type': 'application/json' }), ...(key && { 'Idempotency-Key': key }) },
    body: body && JSON.stringify(body),
  })
  if (!response.ok) {
    const { error } = await response.json() as { error: { code: string } }
    const messages: Record<string, string> = {
      TERMS_NOT_ACCEPTED: 'РЈСЃР»РѕРІРёСЏ РёР·РјРµРЅРёР»РёСЃСЊ. РћР±РЅРѕРІРёС‚Рµ СЃС‚СЂР°РЅРёС†Сѓ Рё РїСЂРѕРІРµСЂСЊС‚Рµ С†РµРЅСѓ.',
      PAUSE_LIMIT_EXCEEDED: 'Р›РёРјРёС‚ РїР°СѓР·С‹ РёСЃС‡РµСЂРїР°РЅ РёР»Рё РІС‹Р±СЂР°РЅ РЅРµРґРѕСЃС‚СѓРїРЅС‹Р№ СЃСЂРѕРє.',
      TRIAL_ALREADY_USED: 'РџСЂРѕР±РЅС‹Р№ РїРµСЂРёРѕРґ СѓР¶Рµ РёСЃРїРѕР»СЊР·РѕРІР°РЅ. РњРѕР¶РЅРѕ РѕС„РѕСЂРјРёС‚СЊ РѕР±С‹С‡РЅСѓСЋ РїРѕРґРїРёСЃРєСѓ.',
      SUBSCRIPTION_ALREADY_EXISTS: 'РЈ РІР°СЃ СѓР¶Рµ РµСЃС‚СЊ РїРѕРґРїРёСЃРєР°.',
    }
    throw new Error(messages[error.code] ?? 'РћРїРµСЂР°С†РёСЋ РІС‹РїРѕР»РЅРёС‚СЊ РЅРµ СѓРґР°Р»РѕСЃСЊ. РћР±РЅРѕРІРёС‚Рµ РґР°РЅРЅС‹Рµ Рё РїРѕРїСЂРѕР±СѓР№С‚Рµ РµС‰С‘ СЂР°Р·.')
  }
}

const button = 'rounded-lg bg-blue-800 px-4 py-2 text-white disabled:opacity-50 focus-visible:outline-2'
const date = (raw: string) => new Date(raw).toLocaleString('ru-RU')

export default function SubscriptionPage() {
  const client = useQueryClient()
  const [accepted, setAccepted] = useState(false)
  const [trial, setTrial] = useState(false)
  const [days, setDays] = useState(1)
  const request = useRef<{ signature: string; key: string }>()
  const plans = useQuery({ queryKey: ['premium', 'plans'], queryFn: ({ signal }) => load<{ items: Plan[] }>('plans', signal), retry: false, gcTime: 0 })
  const current = useQuery({ queryKey: ['premium', 'current'], queryFn: ({ signal }) => load<Subscription>('subscription', signal, true), retry: false, gcTime: 0 })
  const action = useMutation({ mutationFn: submit, onSuccess: async () => {
    request.current = undefined
    setAccepted(false)
    await client.invalidateQueries({ queryKey: ['premium'] })
  } })
  const plan = plans.data?.items[0]
  const sub = current.data
  const price = plan && (plan.price_minor / 100).toLocaleString('ru-RU', { style: 'currency', currency: 'RUB' })
  function purchase() {
    if (!plan || !accepted) return
    const body = { plan_code: plan.code, payment_token: 'tok_success', trial, terms_accepted: true, terms_version: plan.terms_version, confirmed_price_minor: plan.price_minor }
    const signature = JSON.stringify(body)
    if (request.current?.signature !== signature) request.current = { signature, key: crypto.randomUUID() }
    action.mutate({ path: '', key: request.current.key, body })
  }
  return <main className="mx-auto grid max-w-2xl gap-4 p-6 text-slate-900">
    <Link to="/auth/login" className="text-blue-800 underline">РђРєРєР°СѓРЅС‚</Link>
    <h1 className="text-3xl font-bold">РџРѕРґРїРёСЃРєР° В«РџСЂРµРјРёСѓРјВ»</h1>
    {(plans.isPending || current.isPending) && <p role="status">Р—Р°РіСЂСѓР¶Р°РµРј СѓСЃР»РѕРІРёСЏвЂ¦</p>}
    {(plans.error || current.error) && <p role="alert">{(plans.error ?? current.error)?.message}</p>}
    {plans.isSuccess && !plan && <p>РЎРµР№С‡Р°СЃ РЅРµС‚ РґРѕСЃС‚СѓРїРЅС‹С… С‚Р°СЂРёС„РѕРІ.</p>}
    {plan && current.isSuccess && <>
      {sub && <section aria-label="РЎРѕСЃС‚РѕСЏРЅРёРµ РїРѕРґРїРёСЃРєРё" className="rounded-xl bg-blue-50 p-4">
        <h2 className="text-xl font-semibold">{statuses[sub.status]}</h2>
        {sub.status === 'paused' && sub.pause_until && <p>РђРІС‚РѕРјР°С‚РёС‡РµСЃРєРѕРµ РІРѕР·РѕР±РЅРѕРІР»РµРЅРёРµ {date(sub.pause_until)}.</p>}
        {sub.status === 'cancelled' && sub.access_until && <p>РџСЂРѕРґР»РµРЅРёРµ РѕС‚РєР»СЋС‡РµРЅРѕ. Р”РѕСЃС‚СѓРї РґРѕ {date(sub.access_until)}. РќРѕРІС‹С… СЃРїРёСЃР°РЅРёР№ РЅРµ Р±СѓРґРµС‚.</p>}
      </section>}
      <p><strong>{price} РІ РјРµСЃСЏС†.</strong> {plan.is_assumption && 'Р”РµРјРѕРЅСЃС‚СЂР°С†РёРѕРЅРЅС‹Р№ С‚Р°СЂРёС„, С†РµРЅР° вЂ” РґРѕРїСѓС‰РµРЅРёРµ.'} РћРїР»Р°С‚Р° РёРјРёС‚РёСЂСѓРµС‚СЃСЏ.</p>
      <p>{plan.cancellation} РџР°СѓР·Р° РґРѕ {plan.pause_max_days} РґРЅРµР№, РѕРґРёРЅ СЂР°Р· Р·Р° {plan.pause_window_months} РјРµСЃ.</p>
      <ul className="grid gap-2">{plan.bonuses.map(b => <li key={b.id}>
        <strong>{b.name}</strong> вЂ” РґРѕ {b.details.monthly_limit} Р·Р° РїРµСЂРёРѕРґ.
        {b.details.percent && ` РЎРєРёРґРєР° ${b.details.percent}%.`}
        {b.details.extra_days && ` РҐСЂР°РЅРµРЅРёРµ РґРѕР»СЊС€Рµ РЅР° ${b.details.extra_days} РґРЅ.`}
        {' '}{b.exclusions}. {b.is_assumption && 'Р”РѕРїСѓС‰РµРЅРёРµ.'}
      </li>)}</ul>
      {(!sub || sub.status === 'expired') && <form className="grid gap-3" onSubmit={e => { e.preventDefault(); purchase() }}>
        <label><input type="checkbox" checked={trial} onChange={e => {setTrial(e.target.checked); setAccepted(false)}} /> РќР°С‡Р°С‚СЊ СЃ РїСЂРѕР±РЅРѕРіРѕ РїРµСЂРёРѕРґР° РЅР° {plan.trial_days} РґРЅ.</label>
        <p>{trial ? 'РџРµСЂРІРѕРµ СЃРїРёСЃР°РЅРёРµ РїРѕСЃР»Рµ РѕРєРѕРЅС‡Р°РЅРёСЏ РїСЂРѕР±РЅРѕРіРѕ РїРµСЂРёРѕРґР°' : 'РџРµСЂРІРѕРµ СЃРїРёСЃР°РЅРёРµ РїСЂРё РїРѕРґРєР»СЋС‡РµРЅРёРё'}, РґР°Р»РµРµ {price} РєР°Р¶РґС‹Р№ РјРµСЃСЏС† РґРѕ РѕС‚РјРµРЅС‹.</p>
        <label><input type="checkbox" required checked={accepted} onChange={e => setAccepted(e.target.checked)} /> РџСЂРёРЅРёРјР°СЋ С†РµРЅСѓ, СЃСЂРѕРєРё СЃРїРёСЃР°РЅРёСЏ Рё СѓСЃР»РѕРІРёСЏ РѕС‚РјРµРЅС‹.</label>
        <button className={button} disabled={!accepted || action.isPending}>РџРѕРґРєР»СЋС‡РёС‚СЊ</button>
      </form>}
      {sub?.available_actions.includes('pause') && <form className="flex flex-wrap items-center gap-2" onSubmit={e => {e.preventDefault(); action.mutate({path:'/pause', body:{days}})}}>
        <label>Р”РЅРµР№ РїР°СѓР·С‹ <input className="w-16 rounded border p-1" type="number" required min={1} max={plan.pause_max_days} value={days} onChange={e => setDays(Number(e.target.value))} /></label>
        <button disabled={action.isPending} className={button}>РџРѕСЃС‚Р°РІРёС‚СЊ РЅР° РїР°СѓР·Сѓ</button>
      </form>}
      {sub?.available_actions.includes('resume') && <button disabled={action.isPending} className={button} onClick={() => action.mutate({path:'/resume'})}>Р’РѕР·РѕР±РЅРѕРІРёС‚СЊ</button>}
      {sub?.available_actions.includes('cancel') && <button disabled={action.isPending} className={button} onClick={() => action.mutate({path:'/cancel'})}>РћС‚РјРµРЅРёС‚СЊ РїРѕРґРїРёСЃРєСѓ</button>}
      {action.isError && <p role="alert">{action.error.message}</p>}
      {action.isPending && <p role="status">РЎРѕС…СЂР°РЅСЏРµРјвЂ¦</p>}
    </>}
  </main>
}
