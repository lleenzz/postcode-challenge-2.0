import { useDeferredValue, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import Header from '../../components/Header/Header'
import Button from '../../components/Button/Button'
import { AuthError, getCsrf } from '../../api/auth'
import { readJson } from '../../api/http'
import { Minus, Plus, ChevronDown, CheckCircle2, Sparkles, TrendingUp, AlertCircle } from 'lucide-react'
import './Calculator.scss'

interface Service {
  code: string
  name: string
  price_minor: number
  is_assumption: boolean
  source: string
  as_of: string
  audience?: string
}

interface Estimate {
  code: string
  name: string
  price_minor: number
  net_minor: number
  total_minor: number
  payback_months: number | null
  break_even_batches: number | null
  is_assumption: boolean
  bonuses: {
    code: string
    name: string
    amount_minor: number
    monthly_cap_minor: number | null
    monthly_count_limit: number | null
    is_assumption: boolean
  }[]
}

interface Quote {
  plans: Estimate[]
  recommended_plan: string | null
  explanation: string
}

const money = (minor: number) => (minor / 100).toLocaleString('ru-RU', { style: 'currency', currency: 'RUB', maximumFractionDigits: 0 })

async function request<T>(path: string, init: RequestInit) {
  const response = await fetch(`/api${path}`, init)
  if (!response.ok) throw new AuthError(response.status)
  return readJson<T>(response)
}

interface Preset {
  id: string
  name: string
  audience: 'b2c' | 'b2b'
  seats?: number
  description: string
  values: Record<string, number>
}

const PRESETS: Preset[] = [
  {
    id: 'rare',
    name: 'Захожу редко',
    audience: 'b2c',
    description: '1-2 посылки в месяц',
    values: {
      shipping_discount: 1,
      packaging_discount: 1,
      courier_discount: 0,
      free_redirect: 0,
      press_discount: 0,
    },
  },
  {
    id: 'medium',
    name: 'Несколько посылок',
    audience: 'b2c',
    description: 'Для покупок и подарков',
    values: {
      shipping_discount: 4,
      packaging_discount: 4,
      courier_discount: 1,
      free_redirect: 1,
      press_discount: 0,
    },
  },
  {
    id: 'active',
    name: 'Активный пользователь',
    audience: 'b2c',
    description: 'Частые отправления и курьер',
    values: {
      shipping_discount: 10,
      packaging_discount: 8,
      courier_discount: 3,
      free_redirect: 2,
      press_discount: 1,
    },
  },
  {
    id: 'company',
    name: 'Для компании',
    audience: 'b2b',
    seats: 5,
    description: 'Корпоративные отправки',
    values: {
      shipping_discount: 40,
      packaging_discount: 35,
      courier_discount: 8,
      po_box_or_fulfillment: 4,
    },
  },
]

function ResultCard({
  plan,
  recommended,
  onSelect
}: {
  plan: Estimate
  recommended: boolean
  onSelect?: (plan: string) => void
}) {
  const isPositive = plan.net_minor > 0

  return (
    <article className={`calculator__plan-card ${recommended ? 'is-recommended' : ''} ${isPositive ? 'is-profitable' : ''}`}>
      <div className="calculator__plan-header">
        <div className="calculator__plan-title-wrap">
          <h3 className="calculator__plan-name">{plan.name}</h3>
          {plan.is_assumption && (
            <span className="calculator__assumption-tag" title="Расчёт основан на допущениях проекта">Допущение</span>
          )}
        </div>

        <div className="calculator__plan-badges">
          {isPositive && (
            <span className="calculator__badge calculator__badge--profitable">
              <TrendingUp size={13} />
              <span>Выгодно</span>
            </span>
          )}
          {recommended && (
            <span className="calculator__badge calculator__badge--recommended">
              <Sparkles size={13} />
              <span>Рекомендуем</span>
            </span>
          )}
        </div>
      </div>

      <div className="calculator__plan-net">
        <div className={`calculator__net-amount ${isPositive ? 'positive' : 'neutral'}`}>
          {isPositive ? `+${money(plan.net_minor)}` : money(plan.net_minor)}
        </div>
        <div className="calculator__net-sub">
          {isPositive ? 'чистая экономия в месяц' : 'после оплаты подписки в месяц'}
        </div>
      </div>

      <div className="calculator__metrics-table">
        <div className="calculator__metric-row">
          <span className="calculator__metric-label">Бонусы и скидки:</span>
          <span className="calculator__metric-val font-semibold">{money(plan.total_minor)}</span>
        </div>
        <div className="calculator__metric-row">
          <span className="calculator__metric-label">Цена подписки:</span>
          <span className="calculator__metric-val">{money(plan.price_minor)} / мес.</span>
        </div>
        <div className="calculator__metric-row">
          <span className="calculator__metric-label">Срок окупаемости:</span>
          <span className="calculator__metric-val">
            {plan.payback_months !== null
              ? `${(plan.payback_months * 30).toLocaleString('ru-RU', { maximumFractionDigits: 1 })} дн.`
              : 'Не окупается'}
          </span>
        </div>
        {plan.break_even_batches !== null && plan.break_even_batches > 1 && (
          <div className="calculator__metric-row">
            <span className="calculator__metric-label">Порог окупаемости:</span>
            <span className="calculator__metric-val">{plan.break_even_batches}× набора</span>
          </div>
        )}
      </div>

      <details className="calculator__bonus-accordion">
        <summary className="calculator__accordion-summary">
          <span>Разбивка по бонусам ({plan.bonuses.length})</span>
          <ChevronDown size={16} className="calculator__accordion-arrow" />
        </summary>
        <ul className="calculator__bonus-list">
          {plan.bonuses.map((bonus) => (
            <li key={bonus.code} className="calculator__bonus-item">
              <div className="calculator__bonus-item-title">
                <span>{bonus.name}</span>
                {bonus.is_assumption && <span className="calculator__bonus-assumption">допущение</span>}
              </div>
              <div className="calculator__bonus-item-val">
                <span className="font-semibold">{money(bonus.amount_minor)}</span>
                {bonus.monthly_cap_minor !== null && (
                  <span className="calculator__bonus-cap">лимит {money(bonus.monthly_cap_minor)}</span>
                )}
                {bonus.monthly_count_limit !== null && (
                  <span className="calculator__bonus-cap">до {bonus.monthly_count_limit} шт.</span>
                )}
              </div>
            </li>
          ))}
        </ul>
      </details>

      <div className="calculator__action-wrap">
        {onSelect ? (
          <Button
            text={`Выбрать «${plan.name}»`}
            variant="btn-blue"
            className="w-full"
            onClick={() => onSelect(plan.code)}
          />
        ) : plan.code === 'business' ? (
          <p className="calculator__b2b-note">Подключение Бизнеса доступно в корпоративном кабинете.</p>
        ) : (
          <Link to={`/profile/subscription?plan=${plan.code}`} className="calculator__btn-link">
            <Button text={`Подключить «${plan.name}»`} variant="btn-blue" className="w-full" />
          </Link>
        )}
      </div>
    </article>
  )
}

export default function Calculator({
  embedded = false,
  ready = true,
  onSelect
}: {
  embedded?: boolean
  ready?: boolean
  onSelect?: (plan: string) => void
}) {
  const path = embedded ? '/demand/calc' : '/calc'
  const Container = embedded ? 'section' : 'main'
  const Title = embedded ? 'h2' : 'h1'

  const [audience, setAudience] = useState<'b2c' | 'b2b'>('b2c')
  const [seats, setSeats] = useState(5)
  const [quantities, setQuantities] = useState<Record<string, number>>({})
  const [activePreset, setActivePreset] = useState<string | null>(null)

  const deferred = useDeferredValue(quantities)

  const catalog = useQuery({
    queryKey: ['calculator-catalog', path],
    queryFn: ({ signal }) => request<{ items: Service[] }>(`${path}/catalog`, { signal }),
    retry: false,
  })

  const services = catalog.data?.items.filter(service => !service.audience || service.audience === audience) ?? []

  const quote = useQuery({
    queryKey: ['calculator-quote', path, audience, seats, deferred],
    queryFn: async ({ signal }) => {
      const { token } = await getCsrf()
      return request<Quote>(path, {
        method: 'POST',
        signal,
        headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': token },
        body: JSON.stringify({
          audience,
          seats: audience === 'b2b' ? seats : 0,
          quantities: Object.fromEntries(services.map(({ code }) => [code, deferred[code] ?? 0])),
        }),
      })
    },
    enabled: ready && Boolean(catalog.data?.items.length),
    retry: false,
  })

  const error = catalog.error ?? quote.error
  const hasProfitablePlan = quote.data?.plans.some(plan => plan.net_minor > 0)

  const handleAudienceChange = (newAudience: 'b2c' | 'b2b') => {
    setAudience(newAudience)
    setQuantities({})
    setActivePreset(null)
  }

  const applyPreset = (preset: Preset) => {
    setActivePreset(preset.id)
    if (audience !== preset.audience) {
      setAudience(preset.audience)
    }
    if (preset.audience === 'b2b' && preset.seats) {
      setSeats(preset.seats)
    }

    const newQuantities: Record<string, number> = {}
    const available = catalog.data?.items.filter(
      s => !s.audience || s.audience === preset.audience
    ) ?? []

    for (const service of available) {
      newQuantities[service.code] = preset.values[service.code] ?? 0
    }

    setQuantities(newQuantities)
  }

  const handleQuantityChange = (code: string, delta: number) => {
    setActivePreset(null)
    setQuantities(prev => {
      const current = prev[code] ?? 0
      const next = Math.max(0, Math.min(10000, current + delta))
      return { ...prev, [code]: next }
    })
  }

  const handleQuantityInput = (code: string, rawVal: string) => {
    setActivePreset(null)
    const val = rawVal === '' ? 0 : parseInt(rawVal, 10)
    if (isNaN(val)) return
    setQuantities(prev => ({
      ...prev,
      [code]: Math.max(0, Math.min(10000, val)),
    }))
  }

  return (
    <>
      {!embedded && <Header />}
      <Container className={embedded ? "calculator calculator--embedded" : "container-page calculator"} aria-labelledby="calculator-title">
        <header className="calculator__page-header">
          <div className="calculator__page-badge">
            <Sparkles size={13} />
            <span>ТАРИФНЫЙ КАЛЬКУЛЯТОР</span>
          </div>
          <Title id="calculator-title" className="calculator__title">Калькулятор выгоды</Title>
          <p className="calculator__desc">
            Укажите привычный объём отправлений и услуг в месяц, чтобы система рассчитала чистую экономию с подпиской «Почта Премиум».
          </p>
        </header>

        {error instanceof AuthError && error.status === 401 ? (
          <div className="calculator__auth-alert" role="alert">
            <AlertCircle size={20} />
            <span><Link to="/auth/login?return=calculator" className="font-semibold underline">Войдите в аккаунт</Link>, чтобы произвести детальный расчёт выгоды.</span>
          </div>
        ) : error ? (
          <div className="calculator__error-alert" role="alert">
            <AlertCircle size={20} />
            <span>Не удалось загрузить каталог или расчёт. Обновите страницу и попробуйте ещё раз.</span>
          </div>
        ) : null}

        {catalog.isPending && (
          <div className="calculator__loading-state" role="status">
            <div className="calculator__spinner" />
            <span>Загружаем каталог услуг…</span>
          </div>
        )}

        {catalog.data?.items.length === 0 && (
          <div className="calculator__empty-state">
            <p>Каталог услуг пока не содержит доступных позиций.</p>
          </div>
        )}

        {Boolean(catalog.data?.items.length) && (
          <div className="calculator__split-grid">
            {/* LEFT COLUMN: Controls & Service Inputs (~58%) */}
            <div className="calculator__inputs-col">
              {/* Segmented Pill Tabs for Audience */}
              <div className="calculator__audience-segment">
                <button
                  type="button"
                  className={`calculator__audience-pill ${audience === 'b2c' ? 'active' : ''}`}
                  onClick={() => handleAudienceChange('b2c')}
                >
                  Для себя (Физлицо)
                </button>
                <button
                  type="button"
                  className={`calculator__audience-pill ${audience === 'b2b' ? 'active' : ''}`}
                  onClick={() => handleAudienceChange('b2b')}
                >
                  Для компании (Бизнес)
                </button>
              </div>

              {/* Quick Presets Row */}
              <div className="calculator__presets-wrapper">
                <span className="calculator__presets-label">Быстрые пресеты:</span>
                <div className="calculator__presets-chips">
                  {PRESETS.map((preset) => {
                    const isSelected = activePreset === preset.id
                    return (
                      <button
                        key={preset.id}
                        type="button"
                        className={`calculator__preset-chip ${isSelected ? 'active' : ''}`}
                        onClick={() => applyPreset(preset)}
                        title={preset.description}
                      >
                        {preset.name}
                      </button>
                    )
                  })}
                </div>
              </div>

              {/* Service Cards Input List */}
              <div className="calculator__services-section">
                <div className="calculator__section-subtitle">
                  <span>Объём услуг в месяц</span>
                </div>

                {/* B2B Seats Selector */}
                {audience === 'b2b' && (
                  <div className="calculator__service-card calculator__service-card--seats">
                    <div className="calculator__service-info">
                      <div className="calculator__service-name">Количество сотрудников (мест)</div>
                      <div className="calculator__service-meta">
                        В базовый тариф включены 5 мест, дополнительные рассчитываются автоматически.
                      </div>
                    </div>
                    <div className="calculator__stepper">
                      <button
                        type="button"
                        className="calculator__stepper-btn"
                        onClick={() => setSeats(prev => Math.max(1, prev - 1))}
                        disabled={seats <= 1}
                        aria-label="Уменьшить количество мест"
                      >
                        <Minus size={16} />
                      </button>
                      <input
                        type="number"
                        min="1"
                        max="10000"
                        className="calculator__stepper-input"
                        value={seats}
                        onChange={(e) => {
                          const v = parseInt(e.target.value, 10)
                          if (!isNaN(v)) setSeats(Math.max(1, Math.min(10000, v)))
                        }}
                      />
                      <button
                        type="button"
                        className="calculator__stepper-btn"
                        onClick={() => setSeats(prev => Math.min(10000, prev + 1))}
                        disabled={seats >= 10000}
                        aria-label="Увеличить количество мест"
                      >
                        <Plus size={16} />
                      </button>
                    </div>
                  </div>
                )}

                {/* Services List */}
                <div className="calculator__services-list">
                  {services.map((service) => {
                    const qty = quantities[service.code] ?? 0
                    return (
                      <div key={service.code} className="calculator__service-card">
                        <div className="calculator__service-info">
                          <div className="calculator__service-name">{service.name}</div>
                          <div className="calculator__service-meta">
                            <span>{money(service.price_minor)} за ед.</span>
                            {service.is_assumption && (
                              <span className="calculator__assumption-tag" title={`${service.source}, актуально на ${service.as_of}`}>
                                · Допущение
                              </span>
                            )}
                          </div>
                        </div>

                        <div className="calculator__stepper">
                          <button
                            type="button"
                            className="calculator__stepper-btn"
                            onClick={() => handleQuantityChange(service.code, -1)}
                            disabled={qty <= 0}
                            aria-label={`Уменьшить количество ${service.name}`}
                          >
                            <Minus size={16} />
                          </button>
                          <input
                            type="number"
                            min="0"
                            max="10000"
                            className="calculator__stepper-input"
                            value={qty === 0 ? '' : qty}
                            placeholder="0"
                            onChange={(e) => handleQuantityInput(service.code, e.target.value)}
                          />
                          <button
                            type="button"
                            className="calculator__stepper-btn"
                            onClick={() => handleQuantityChange(service.code, 1)}
                            disabled={qty >= 10000}
                            aria-label={`Увеличить количество ${service.name}`}
                          >
                            <Plus size={16} />
                          </button>
                        </div>
                      </div>
                    )
                  })}
                </div>
              </div>

              {/* Accordion "Как посчитано" */}
              <details className="calculator__how-it-works">
                <summary className="calculator__how-it-works-summary">
                  <span>Как производятся расчёты</span>
                  <ChevronDown size={16} className="calculator__how-it-works-arrow" />
                </summary>
                <div className="calculator__how-it-works-content">
                  <p>
                    Складываем скидки в пределах месячных лимитов и возврат баллами по демонстрационным ценам.
                    Баллы оцениваем по курсу 1 балл = 1 ₽. Вычитаем стоимость подписки и дополнительных рабочих мест.
                    Пробный период, партнёрские предложения и немонетарные бонусы не входят в расчёт.
                  </p>
                </div>
              </details>
            </div>

            {/* RIGHT COLUMN: Results & Verdict (~42%) */}
            <div className="calculator__results-col" aria-label="Результаты расчёта">
              {quote.isFetching && (
                <div className="calculator__fetching-indicator" role="status">
                  <div className="calculator__spinner-sm" />
                  <span>Пересчитываем выгоду…</span>
                </div>
              )}

              {/* Honest Verdict Card (shown when no plan is profitable) */}
              {quote.data && !hasProfitablePlan && (
                <div className="calculator__verdict-card">
                  <div className="calculator__verdict-header">
                    <CheckCircle2 size={18} className="calculator__verdict-icon" />
                    <span className="calculator__verdict-title">Честный вердикт</span>
                  </div>
                  <p className="calculator__verdict-text">
                    При таком объёме подписка не окупится — выгоднее пользоваться обычной Почтой без переплаты.
                  </p>
                </div>
              )}

              {/* Quote Explanation Banner if profitable */}
              {quote.data && hasProfitablePlan && (
                <div className="calculator__explanation-card">
                  <Sparkles size={18} className="calculator__explanation-icon" />
                  <p className="calculator__explanation-text">{quote.data.explanation}</p>
                </div>
              )}

              {/* Plans Results Cards */}
              {quote.data && (
                <div className="calculator__plans-list">
                  {quote.data.plans.map((plan) => (
                    <ResultCard
                      key={plan.code}
                      plan={plan}
                      recommended={plan.code === quote.data.recommended_plan}
                      onSelect={onSelect}
                    />
                  ))}
                </div>
              )}
            </div>
          </div>
        )}
      </Container>
    </>
  )
}
