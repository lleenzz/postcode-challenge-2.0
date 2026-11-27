import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { getCsrf, loadSession } from '../../api/auth'
import { readJson } from '../../api/http'

interface Order {
  id: number
  service: string
  spent_minor: number
  earned_minor: number
  refunded_at: string | null
}

interface Overview {
  balance_minor: number
  next_expiry: string | null
  catalog: { code: string; name: string; price_minor: number }[]
  history: Order[]
}

interface Quote {
  total_minor: number
  paid_minor: number
  spent_minor: number
  earned_minor: number
  max_spend_minor: number
}

const rubles = new Intl.NumberFormat('ru-RU', { style: 'currency', currency: 'RUB' })
const money = (minor: number) => rubles.format(minor / 100)
const base = '/api/cashback'

async function post<T>(path: string, body?: object, key?: string): Promise<T> {
  const { token } = await getCsrf()
  const response = await fetch(base + path, {
    method: 'POST',
    headers: {
      'X-CSRF-Token': token,
      ...(body && { 'Content-Type': 'application/json' }),
      ...(key && { 'Idempotency-Key': key }),
    },
    body: body && JSON.stringify(body),
  })
  if (!response.ok) throw new Error('Запрос не выполнен. Проверьте доступные баллы и повторите попытку.')
  return readJson<T>(response)
}

export default function Cashback() {
  const client = useQueryClient()
  const session = useQuery({ queryKey: ['session'], queryFn: ({ signal }) => loadSession(signal), retry: false })
  const [pages, setPages] = useState([0])
  const [service, setService] = useState('shipping')
  const [usePoints, setUsePoints] = useState(false)
  const [preview, setPreview] = useState<{ quote: Quote; key: string }>()
  const [refundKeys] = useState(() => new Map<number, string>())
  const before = pages[pages.length - 1]
  const overview = useQuery({
    queryKey: ['cashback', session.data?.id, before],
    enabled: !!session.data,
    queryFn: async ({ signal }) => {
      const response = await fetch(before ? `${base}?before=${before}` : base, { signal })
      if (!response.ok) throw new Error('Не удалось загрузить баллы.')
      return readJson<Overview>(response)
    },
  })
  const invalidate = () => Promise.all([
    client.invalidateQueries({ queryKey: ['cashback', session.data?.id] }),
    client.invalidateQueries({ queryKey: ['subscription', 'summary'] }),
  ])
  const quote = useMutation({
    mutationFn: () => post<Quote>('/quote', { service, quantity: 1, spend_minor: usePoints ? overview.data?.balance_minor ?? 0 : 0 }),
    onSuccess: (value) => setPreview({ quote: value, key: crypto.randomUUID() }),
  })
  const payment = useMutation({
    mutationFn: (value: NonNullable<typeof preview>) =>
      post<Quote>('/orders', { service, quantity: 1, spend_minor: value.quote.spent_minor }, value.key),
    onSuccess: async () => {
      setPreview(undefined)
      setPages([0])
      await invalidate()
    },
  })
  const refund = useMutation({
    mutationFn: (id: number) => {
      const key = refundKeys.get(id) ?? crypto.randomUUID()
      refundKeys.set(id, key)
      return post(`/orders/${id}/refund`, undefined, key)
    },
    onSuccess: invalidate,
  })
  const data = overview.data
  const busy = quote.isPending || payment.isPending || refund.isPending
  const error = payment.error ?? quote.error ?? refund.error

  return (
    <section className="cabinet-workspace space-y-4">
      <h1>Почтовый кэшбэк</h1>
      <p>1 балл = 1 ₽. Баллы действуют один год. Цены и списание до 30% — допущения пилота.</p>
      {overview.isPending && <p role="status">Загружаем баланс…</p>}
      {overview.isError && <p role="alert">Не удалось загрузить кэшбэк. <button type="button" onClick={() => void overview.refetch()}>Повторить</button></p>}
      {data && (
        <>
          <div className="rounded-post-card bg-post-cream p-4">
            <p>Баланс <strong>{money(data.balance_minor)}</strong></p>
            {data.next_expiry && <p>Ближайшее сгорание {new Date(data.next_expiry).toLocaleDateString('ru-RU', { timeZone: 'Europe/Moscow' })}</p>}
          </div>
          <h2>Пробный заказ</h2>
          <label className="block">Услуга <select value={service} disabled={busy} onChange={event => {
            setService(event.target.value)
            setPreview(undefined)
          }}>
            {data.catalog.map(item => <option value={item.code} key={item.code}>{item.name} · {money(item.price_minor)}</option>)}
          </select></label>
          <label className="block"><input type="checkbox" checked={usePoints} disabled={busy} onChange={event => {
            setUsePoints(event.target.checked)
            setPreview(undefined)
          }} /> Списать доступные баллы</label>
          <button type="button" disabled={busy} onClick={() => { payment.reset(); setPreview(undefined); quote.mutate() }}>Рассчитать</button>
          {preview && (
            <div>
              <p>Стоимость {money(preview.quote.total_minor)} · Списание {money(preview.quote.spent_minor)} · К оплате {money(preview.quote.paid_minor)} · Начисление {money(preview.quote.earned_minor)}</p>
              <button type="button" disabled={busy} onClick={() => payment.mutate(preview)}>Имитировать оплату</button>
            </div>
          )}
          {payment.isSuccess && <p role="status">Заказ оплачен.</p>}
          {error && <p role="alert">{error.message}</p>}
          <h2>История операций</h2>
          {data.history.length === 0 && <p>Операций пока нет.</p>}
          <ul>
            {data.history.map(order => (
              <li key={order.id}>
                Заказ №{order.id} · {data.catalog.find(item => item.code === order.service)?.name ?? order.service} · Начислено {money(order.earned_minor)} · Списано {money(order.spent_minor)}
                {order.refunded_at
                  ? ' · Возвращён'
                  : <button className="ml-2" type="button" disabled={busy} onClick={() => refund.mutate(order.id)}>Оформить возврат</button>}
              </li>
            ))}
          </ul>
          {pages.length > 1 && <button type="button" onClick={() => setPages(pages.slice(0, -1))}>Назад</button>}
          {data.history.length === 20 && <button type="button" onClick={() => setPages([...pages, data.history[19].id])}>Далее</button>}
        </>
      )}
    </section>
  )
}
