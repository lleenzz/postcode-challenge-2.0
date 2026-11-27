import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ArrowDownLeft, ArrowUpRight, Calculator, Coins, Gift, RotateCcw } from 'lucide-react'
import { getCsrf, loadSession } from '../../api/auth'
import { readJson } from '../../api/http'
import Button from '../../components/Button/Button'
import Checkbox from '../../components/Checkbox/Checkbox'
import CabinetSection from '../shared/CabinetSection/CabinetSection'
import ProfileSectionTabs from './shared/ProfileSectionTabs'
import './Cashback.scss'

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
  const invalidate = () =>
    Promise.all([
      client.invalidateQueries({ queryKey: ['cashback', session.data?.id] }),
      client.invalidateQueries({ queryKey: ['subscription', 'summary'] }),
    ])
  const quote = useMutation({
    mutationFn: () =>
      post<Quote>('/quote', {
        service,
        quantity: 1,
        spend_minor: usePoints ? overview.data?.balance_minor ?? 0 : 0,
      }),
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

  const activeOrders = data?.history.filter((order) => !order.refunded_at) ?? []
  const refundedCount = data ? data.history.length - activeOrders.length : 0
  const earnedPeriodMinor = activeOrders.reduce((sum, order) => sum + order.earned_minor, 0)
  const spentPeriodMinor = activeOrders.reduce((sum, order) => sum + order.spent_minor, 0)

  const tabs = [
    {
      id: 'bonuses',
      label: 'Лимиты и бонусы',
      to: '/profile/bonuses',
      icon: <Gift size={16} aria-hidden="true" />,
      isActive: false,
    },
    {
      id: 'cashback',
      label: 'Кэшбэк',
      to: '/profile/cashback',
      icon: <Coins size={16} aria-hidden="true" />,
      isActive: true,
    },
  ]

  return (
    <CabinetSection
      title="Выгода и кэшбэк"
      description="Лимиты по тарифу, дополнительные привилегии и начисление почтового кэшбэка."
    >
      <ProfileSectionTabs ariaLabel="Разделы выгоды и кэшбэка" tabs={tabs} />

      <div className="profile-cashback">
        {overview.isPending && (
          <div className="cabinet-data__card profile-cashback__loading" role="status">
            Загружаем баланс…
          </div>
        )}

        {overview.isError && (
          <div className="cabinet-data__error profile-cashback__error" role="alert">
            <span>Не удалось загрузить кэшбэк.</span>
            <Button text="Повторить" variant="btn-outline" size="sm" onClick={() => void overview.refetch()} />
          </div>
        )}

        {data && (
          <>
            {/* KPI Row */}
            <div className="profile-cashback__kpi-grid">
              <article className="cabinet-data__card profile-cashback__kpi profile-cashback__kpi--green">
                <div className="profile-cashback__kpi-head">
                  <span className="profile-cashback__kpi-icon profile-cashback__kpi-icon--green">
                    <Coins size={18} aria-hidden="true" />
                  </span>
                  <h2>Доступно баллов</h2>
                </div>
                <p className="profile-cashback__kpi-value profile-cashback__kpi-value--green">
                  {money(data.balance_minor)}
                </p>
                <p className="profile-cashback__kpi-meta">
                  1 балл = 1 ₽ · действуют 1 год
                  {data.next_expiry &&
                    ` · ближайшее сгорание ${new Date(data.next_expiry).toLocaleDateString('ru-RU', { timeZone: 'Europe/Moscow' })}`}
                </p>
              </article>

              <article className="cabinet-data__card profile-cashback__kpi">
                <div className="profile-cashback__kpi-head">
                  <span className="profile-cashback__kpi-icon profile-cashback__kpi-icon--blue">
                    <ArrowDownLeft size={18} aria-hidden="true" />
                  </span>
                  <h2>Начислено за период</h2>
                </div>
                <p className="profile-cashback__kpi-value">{money(earnedPeriodMinor)}</p>
                <p className="profile-cashback__kpi-meta">
                  По {activeOrders.length} активным заказам на странице
                </p>
              </article>

              <article className="cabinet-data__card profile-cashback__kpi">
                <div className="profile-cashback__kpi-head">
                  <span className="profile-cashback__kpi-icon profile-cashback__kpi-icon--sand">
                    <ArrowUpRight size={18} aria-hidden="true" />
                  </span>
                  <h2>Использовано баллов</h2>
                </div>
                <p className="profile-cashback__kpi-value">{money(spentPeriodMinor)}</p>
                <p className="profile-cashback__kpi-meta">
                  Списание до 30% стоимости{refundedCount > 0 ? ` · возвратов: ${refundedCount}` : ''}
                </p>
              </article>
            </div>

            {/* Order Calculation & Action */}
            <article className="cabinet-data__card profile-cashback__order-card">
              <div className="profile-cashback__card-head">
                <span className="profile-cashback__kpi-icon profile-cashback__kpi-icon--blue">
                  <Calculator size={18} aria-hidden="true" />
                </span>
                <div>
                  <h2>Оформление заказа с кэшбэком</h2>
                  <p>Выберите почтовую услугу, рассчитайте списание баллов и посмотрите начисление.</p>
                </div>
              </div>

              <div className="profile-cashback__order-controls">
                <label className="profile-cashback__field">
                  <span>Услуга</span>
                  <select
                    value={service}
                    disabled={busy}
                    onChange={(event) => {
                      setService(event.target.value)
                      setPreview(undefined)
                    }}
                  >
                    {data.catalog.map((item) => (
                      <option value={item.code} key={item.code}>
                        {item.name} · {money(item.price_minor)}
                      </option>
                    ))}
                  </select>
                </label>

                <div className="profile-cashback__checkbox-wrap">
                  <Checkbox
                    checked={usePoints}
                    disabled={busy}
                    label="Списать доступные баллы"
                    onChange={(event) => {
                      setUsePoints(event.target.checked)
                      setPreview(undefined)
                    }}
                  />
                </div>

                <Button
                  type="button"
                  variant="btn-outline"
                  size="sm"
                  text={quote.isPending ? 'Считаем…' : 'Рассчитать'}
                  disabled={busy}
                  onClick={() => {
                    payment.reset()
                    setPreview(undefined)
                    quote.mutate()
                  }}
                />
              </div>

              {preview && (
                <div className="profile-cashback__quote">
                  <div className="profile-cashback__quote-grid">
                    <div>
                      <span>Стоимость</span>
                      <strong>{money(preview.quote.total_minor)}</strong>
                    </div>
                    <div>
                      <span>Списание</span>
                      <strong>{money(preview.quote.spent_minor)}</strong>
                    </div>
                    <div>
                      <span>К оплате</span>
                      <strong>{money(preview.quote.paid_minor)}</strong>
                    </div>
                    <div>
                      <span>Начисление</span>
                      <strong className="is-green">+{money(preview.quote.earned_minor)}</strong>
                    </div>
                  </div>
                  <Button
                    type="button"
                    variant="btn-blue"
                    size="sm"
                    text={payment.isPending ? 'Оформляем…' : 'Оплатить заказ'}
                    disabled={busy}
                    onClick={() => payment.mutate(preview)}
                  />
                </div>
              )}

              {payment.isSuccess && (
                <p className="profile-cashback__status" role="status">
                  Заказ оплачен.
                </p>
              )}
              {error && (
                <p className="cabinet-data__error" role="alert">
                  {error.message}
                </p>
              )}
            </article>

            {/* History Table / Cards */}
            <article className="cabinet-data__card profile-cashback__history-card">
              <div className="profile-cashback__history-head">
                <h2>История начислений и заказов</h2>
                <span className="profile-cashback__count">
                  {data.history.length > 0 ? `Записей: ${data.history.length}` : 'Пусто'}
                </span>
              </div>

              {data.history.length === 0 ? (
                <div className="profile-cashback__empty">
                  <p>Операций по кэшбэку пока нет — рассчитайте и оформите первый заказ выше.</p>
                </div>
              ) : (
                <div className="profile-cashback__table-wrap">
                  <div className="profile-cashback__table-head" aria-hidden="true">
                    <span>Заказ</span>
                    <span>Услуга</span>
                    <span>Начислено</span>
                    <span>Списано</span>
                    <span>Статус и действие</span>
                  </div>

                  <ul className="profile-cashback__list">
                    {data.history.map((order) => {
                      const serviceName =
                        data.catalog.find((item) => item.code === order.service)?.name ?? order.service
                      return (
                        <li className="profile-cashback__row" key={order.id}>
                          <div className="profile-cashback__cell profile-cashback__cell--id">
                            <span className="profile-cashback__mobile-label">Заказ</span>
                            <strong>Заказ №{order.id}</strong>
                          </div>
                          <div className="profile-cashback__cell profile-cashback__cell--service">
                            <span className="profile-cashback__mobile-label">Услуга</span>
                            <span>{serviceName}</span>
                          </div>
                          <div className="profile-cashback__cell profile-cashback__cell--earned">
                            <span className="profile-cashback__mobile-label">Начислено</span>
                            <strong className={order.earned_minor > 0 ? 'is-green' : ''}>
                              {order.earned_minor > 0 ? `+${money(order.earned_minor)}` : money(order.earned_minor)}
                            </strong>
                          </div>
                          <div className="profile-cashback__cell profile-cashback__cell--spent">
                            <span className="profile-cashback__mobile-label">Списано</span>
                            <span>{order.spent_minor > 0 ? `−${money(order.spent_minor)}` : money(order.spent_minor)}</span>
                          </div>
                          <div className="profile-cashback__cell profile-cashback__cell--action">
                            {order.refunded_at ? (
                              <span className="profile-cashback__refund-badge">Возвращён</span>
                            ) : (
                              <Button
                                type="button"
                                variant="btn-outline"
                                size="sm"
                                icon={<RotateCcw size={14} aria-hidden="true" />}
                                text="Оформить возврат"
                                disabled={busy}
                                onClick={() => refund.mutate(order.id)}
                              />
                            )}
                          </div>
                        </li>
                      )
                    })}
                  </ul>
                </div>
              )}

              {(pages.length > 1 || data.history.length === 20) && (
                <div className="profile-cashback__pagination">
                  {pages.length > 1 && (
                    <Button
                      type="button"
                      variant="btn-outline"
                      size="sm"
                      text="Назад"
                      onClick={() => setPages(pages.slice(0, -1))}
                    />
                  )}
                  {data.history.length === 20 && (
                    <Button
                      type="button"
                      variant="btn-outline"
                      size="sm"
                      text="Далее"
                      onClick={() => setPages([...pages, data.history[19].id])}
                    />
                  )}
                </div>
              )}
            </article>
          </>
        )}
      </div>
    </CabinetSection>
  )
}
