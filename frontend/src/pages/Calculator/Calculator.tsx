import { useDeferredValue, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Link, useSearchParams } from 'react-router-dom'
import {
  AlertCircle,
  ArrowRight,
  Calculator as CalculatorIcon,
  CheckCircle2,
  ChevronDown,
  Minus,
  Plus,
  Sparkles,
  TrendingUp,
} from 'lucide-react'
import Header from '../../components/Header/Header'
import Logo from '../../components/Logo/Logo'
import { AuthError, getCsrf } from '../../api/auth'
import { fetchCategories } from '../../api/economy'
import { readJson } from '../../api/http'
import { SLUG_TO_PREORDER_CODE, type TariffSlug } from '../../data/tariffs'
import './Calculator.scss'

interface Service {
  code: string
  name: string
}

interface Plan {
  code: TariffSlug
  name: string
  categories: string[]
  price_kopecks: number
  base_budget_kopecks: number
  extra_budget_kopecks: number
  base_savings_kopecks: number
  extra_savings_kopecks: number
  net_savings_kopecks: number
  with_subscription_kopecks: number
  extra_seats: number
  seat_cost_kopecks: number
  seat_base_kopecks: number
  seat_extra_kopecks: number
}

interface Quote {
  items: Plan[]
  without_subscription_kopecks: number
  recommended_tariff?: TariffSlug
  hint?: { shipments: number; name: string; net_savings_kopecks: number }
}

interface Preset {
  id: string
  name: string
  audience: 'b2c' | 'b2b'
  seats?: number
  description: string
  values: Record<string, number>
}

const B2C_PRESETS: Preset[] = [
  {
    id: 'rare',
    name: 'Захожу редко',
    audience: 'b2c',
    description: '1–2 посылки в месяц',
    values: {
      shipping: 1,
      packaging: 0,
      courier: 0,
      return: 0,
    },
  },
  {
    id: 'medium',
    name: 'Несколько посылок',
    audience: 'b2c',
    description: 'Для покупок и подарков',
    values: {
      shipping: 4,
      packaging: 2,
      courier: 1,
      return: 1,
    },
  },
  {
    id: 'active',
    name: 'Активный пользователь',
    audience: 'b2c',
    description: 'Частые отправления и курьер',
    values: {
      shipping: 10,
      packaging: 8,
      courier: 3,
      return: 2,
    },
  },
]

const B2B_PRESETS: Preset[] = [
  {
    id: 'small-business',
    name: 'Малый бизнес',
    audience: 'b2b',
    seats: 5,
    description: 'До 15 отправлений в месяц',
    values: {
      shipping: 15,
      packaging: 5,
      courier: 2,
    },
  },
  {
    id: 'ecommerce',
    name: 'Интернет-магазин',
    audience: 'b2b',
    seats: 5,
    description: 'Регулярные отправки заказов',
    values: {
      shipping: 45,
      packaging: 8,
      courier: 4,
    },
  },
  {
    id: 'batch-shipping',
    name: 'Партионные отправки',
    audience: 'b2b',
    seats: 8,
    description: 'Крупный объём и команда',
    values: {
      shipping: 90,
      packaging: 20,
      courier: 10,
    },
  },
]

function formatMoney(minor: number): string {
  const hasKopecks = Math.abs(minor) % 100 !== 0
  return (minor / 100).toLocaleString('ru-RU', {
    style: 'currency',
    currency: 'RUB',
    minimumFractionDigits: hasKopecks ? 2 : 0,
    maximumFractionDigits: 2,
  })
}

function formatNetAmount(netMinor: number): string {
  if (netMinor > 0) return `+${formatMoney(netMinor)} / мес`
  if (netMinor < 0) return `−${formatMoney(Math.abs(netMinor))} / мес`
  return `${formatMoney(0)} / мес`
}

async function request<T>(path: string, init: RequestInit) {
  const response = await fetch(`/api${path}`, init)
  if (!response.ok) throw new AuthError(response.status)
  return readJson<T>(response)
}

function ResultCard({
  plan,
  recommended,
  seats,
  categoryNames,
  familyNote,
  onSelect,
}: {
  plan: Plan
  recommended: boolean
  seats: number
  categoryNames: Record<string, string>
  familyNote?: string
  onSelect?: (plan: string) => void
}) {
  const isPositive = plan.net_savings_kopecks > 0
  const query = new URLSearchParams({ plan: plan.code, seats: String(seats) })
  for (const category of plan.categories) query.append('category', category)
  const route = plan.code === 'business' ? '/business/subscription/versioned' : '/profile/subscription/versioned'
  const connectHref = route + '?' + query.toString()
  const metrics = [
    ['Обычные скидки', formatMoney(plan.base_savings_kopecks) + ' из ' + formatMoney(plan.base_budget_kopecks)],
    ['Специальные скидки', formatMoney(plan.extra_savings_kopecks) + ' из ' + formatMoney(plan.extra_budget_kopecks)],
    ['Подписка за 30 дней', formatMoney(plan.price_kopecks)],
    ['Расходы с подпиской', formatMoney(plan.with_subscription_kopecks)],
  ]

  return (
    <article
      className={`calculator__plan-card${recommended ? ' is-recommended' : ''}${isPositive ? ' is-profitable' : ''}`}
    >
      <div className="calculator__plan-header">
        <div className="calculator__plan-title-group">
          <h3 className="calculator__plan-name">{plan.name}</h3>
          {familyNote && <span className="calculator__plan-audience-note">{familyNote}</span>}
        </div>

        {recommended ? (
          <span className="calculator__badge calculator__badge--recommended">
            <Sparkles size={13} />
            <span>Оптимальный выбор</span>
          </span>
        ) : isPositive ? (
          <span className="calculator__badge calculator__badge--profitable">
            <TrendingUp size={13} />
            <span>Выгодно</span>
          </span>
        ) : (
          <span className="calculator__badge calculator__badge--neutral">
            <span>Не окупается</span>
          </span>
        )}
      </div>

      <div className="calculator__plan-net">
        <div className={`calculator__net-amount ${isPositive ? 'positive' : 'neutral'}`}>
          {formatNetAmount(plan.net_savings_kopecks)}
        </div>
        <div className="calculator__net-sub">
          {isPositive
            ? 'чистая экономия после оплаты подписки'
            : 'чистый итог после оплаты подписки'}
        </div>
      </div>

      <div className="calculator__metrics-table">
        {metrics.map(([label, value]) => (
          <div key={label} className="calculator__metric-row">
            <span className="calculator__metric-label">{label}</span>
            <span className="calculator__metric-val">{value}</span>
          </div>
        ))}
      </div>

      {plan.categories.length > 0 && (
        <p className="calculator__net-sub">
          Категории: {plan.categories.map(code => categoryNames[code] ?? code).join(', ')}.
        </p>
      )}
      {plan.extra_seats > 0 && (
        <p className="calculator__net-sub">
          Дополнительных мест {plan.extra_seats}. Доплата {formatMoney(plan.seat_cost_kopecks)},
          увеличение обычного лимита на {formatMoney(plan.seat_base_kopecks)} и специального на {formatMoney(plan.seat_extra_kopecks)}.
        </p>
      )}
      <div className="calculator__action-row">
        {isPositive && (onSelect ? (
          <button
            type="button"
            className="calculator__btn calculator__btn--primary"
            onClick={() => onSelect(SLUG_TO_PREORDER_CODE[plan.code])}
          >
            Подключить
          </button>
        ) : (
          <Link to={connectHref} className="calculator__btn calculator__btn--primary">
            Подключить
          </Link>
        ))}

        <Link to={`/plans/${plan.code}`} className="calculator__btn calculator__btn--secondary">
          <span>Подробнее</span>
          <ArrowRight size={15} />
        </Link>
      </div>
    </article>
  )
}

export default function Calculator({
  embedded = false,
  ready = true,
  onSelect,
}: {
  embedded?: boolean
  ready?: boolean
  onSelect?: (plan: string) => void
}) {
  const path = '/demand/calc/subscription'
  const Title = embedded ? 'h2' : 'h1'

  const [params] = useSearchParams()
  const [audience, setAudience] = useState<'b2c' | 'b2b'>(params.get('mode') === 'b2b' ? 'b2b' : 'b2c')
  const [seats, setSeats] = useState(audience === 'b2b' ? 5 : 1)
  const [quantities, setQuantities] = useState<Record<string, number>>({})
  const [activePreset, setActivePreset] = useState<string | null>(null)

  const deferred = useDeferredValue(quantities)

  const catalog = useQuery({
    queryKey: ['calculator-catalog', path],
    queryFn: ({ signal }) => request<Record<'b2c' | 'b2b', Service[]>>(path, { signal }),
    retry: false,
  })

  const categories = useQuery({
    queryKey: ['tariff-categories'],
    queryFn: ({ signal }) => fetchCategories(signal),
  })
  const categoryNames = Object.fromEntries((categories.data?.items ?? []).map(item => [item.code, item.name]))
  const services = catalog.data?.[audience] ?? []
  const exceedsShipments = (quantities.packaging ?? 0) > (quantities.shipping ?? 0) ||
    (quantities.fragile ?? 0) > (quantities.shipping ?? 0)
  const deferredInvalid = (deferred.packaging ?? 0) > (deferred.shipping ?? 0) ||
    (deferred.fragile ?? 0) > (deferred.shipping ?? 0)
  const hasServices = services.some(({ code }) => (quantities[code] ?? 0) > 0)
  const hasDeferredServices = services.some(({ code }) => (deferred[code] ?? 0) > 0)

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
          seats,
          quantities: Object.fromEntries(services.map(({ code }) => [code, deferred[code] ?? 0])),
        }),
      })
    },
    enabled: ready && services.length > 0 && !deferredInvalid && hasDeferredServices,
    retry: false,
  })

  const result = ready && hasServices && !exceedsShipments && deferred === quantities ? quote.data : undefined
  const error = catalog.error ?? (!exceedsShipments && hasServices ? quote.error : null)
  const presets = audience === 'b2b' ? B2B_PRESETS : B2C_PRESETS
  const isSingleB2C = audience === 'b2c' && seats === 1
  const recommendedCode = result
    ? isSingleB2C
      ? result.items
          .filter((item) => item.code !== 'family' && item.net_savings_kopecks > 0)
          .sort((a, b) => b.net_savings_kopecks - a.net_savings_kopecks || a.price_kopecks - b.price_kopecks)[0]?.code
      : result.recommended_tariff
    : undefined
  const recommendedPlan = result?.items.find((item) => item.code === recommendedCode)
  const displayedPlans = result
    ? isSingleB2C
      ? [
          ...result.items.filter((item) => item.code !== 'family'),
          ...result.items.filter((item) => item.code === 'family'),
        ]
      : result.items
    : []

  const handleAudienceChange = (newAudience: 'b2c' | 'b2b') => {
    setAudience(newAudience)
    setQuantities({})
    setActivePreset(null)
    setSeats(newAudience === 'b2b' ? 5 : 1)
  }

  const applyPreset = (preset: Preset) => {
    setActivePreset(preset.id)
    setSeats(preset.seats ?? 1)

    const newQuantities: Record<string, number> = {}
    const available =
      catalog.data?.[preset.audience] ?? []

    for (const service of available) {
      newQuantities[service.code] = preset.values[service.code] ?? 0
    }

    setQuantities(newQuantities)
  }

  const handleQuantityChange = (code: string, delta: number) => {
    setActivePreset(null)
    setQuantities((prev) => {
      const current = prev[code] ?? 0
      const next = Math.max(0, Math.min(10000, current + delta))
      return { ...prev, [code]: next }
    })
  }

  const handleQuantityInput = (code: string, rawVal: string) => {
    setActivePreset(null)
    const val = rawVal === '' ? 0 : parseInt(rawVal, 10)
    if (!Number.isInteger(val)) return
    setQuantities((prev) => ({
      ...prev,
      [code]: Math.max(0, Math.min(10000, val)),
    }))
  }

  const calculatorBody = (
    <div className="calculator__inner">
      {error instanceof AuthError && error.status === 401 ? (
        <div className="calculator__auth-alert" role="alert">
          <AlertCircle size={20} />
          <span>
            <Link to="/auth/login?return=calculator" className="calculator__auth-link">
              Войдите в аккаунт
            </Link>
            , чтобы произвести детальный расчёт выгоды.
          </span>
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

      {catalog.data?.[audience].length === 0 && (
        <div className="calculator__empty-state">
          <p>Каталог услуг пока не содержит доступных позиций.</p>
        </div>
      )}

      {Boolean(catalog.data?.[audience].length) && (
        <div className="calculator__split-grid">
          {/* LEFT COLUMN: Controls & Service Inputs */}
          <div className="calculator__inputs-col">
            <div className="calculator__audience-segment" role="tablist" aria-label="Формат подписки">
              <button
                type="button"
                role="tab"
                aria-selected={audience === 'b2c'}
                className={`calculator__audience-pill${audience === 'b2c' ? ' active' : ''}`}
                onClick={() => handleAudienceChange('b2c')}
              >
                Для себя (Физлицо)
              </button>
              <button
                type="button"
                role="tab"
                aria-selected={audience === 'b2b'}
                className={`calculator__audience-pill${audience === 'b2b' ? ' active' : ''}`}
                onClick={() => handleAudienceChange('b2b')}
              >
                Для компании (Бизнес)
              </button>
            </div>

            <div className="calculator__presets-wrapper">
              <span className="calculator__presets-label">Быстрые пресеты</span>
              <div className="calculator__presets-chips">
                {presets.map((preset) => {
                  const isSelected = activePreset === preset.id
                  return (
                    <button
                      key={preset.id}
                      type="button"
                      className={`calculator__preset-chip${isSelected ? ' active' : ''}`}
                      onClick={() => applyPreset(preset)}
                      title={preset.description}
                    >
                      {preset.name}
                    </button>
                  )
                })}
              </div>
            </div>

            <div className="calculator__services-section">
              <div className="calculator__section-subtitle">
                <span>Объём услуг в месяц</span>
              </div>

              {(
                <div className="calculator__service-card calculator__service-card--seats">
                  <div className="calculator__service-info">
                    <div className="calculator__service-name">{audience === 'b2b' ? 'Количество сотрудников' : 'Количество участников'}</div>
                    <div className="calculator__service-meta">
                      При выборе тарифа для группы скидки и лимиты общие.
                    </div>
                  </div>
                  <div className="calculator__stepper">
                    <button
                      type="button"
                      className="calculator__stepper-btn"
                      onClick={() => {
                        setActivePreset(null)
                        setSeats((prev) => Math.max(1, prev - 1))
                      }}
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
                      aria-label="Количество мест"
                      value={seats}
                      onWheel={(e) => e.currentTarget.blur()}
                      onChange={(e) => {
                        setActivePreset(null)
                        const v = Number(e.target.value)
                        if (Number.isInteger(v)) setSeats(Math.max(1, Math.min(10000, v)))
                      }}
                    />
                    <button
                      type="button"
                      className="calculator__stepper-btn"
                      onClick={() => {
                        setActivePreset(null)
                        setSeats((prev) => Math.min(10000, prev + 1))
                      }}
                      disabled={seats >= 10000}
                      aria-label="Увеличить количество мест"
                    >
                      <Plus size={16} />
                    </button>
                  </div>
                </div>
              )}

              {exceedsShipments && <p role="alert">Упаковок и отметок «Осторожно» должно быть не больше, чем посылок.</p>}
              <div className="calculator__services-list">
                {services.map((service) => {
                  const qty = quantities[service.code] ?? 0
                  return (
                    <div key={service.code} className="calculator__service-card">
                      <div className="calculator__service-info">
                        <div className="calculator__service-name">{service.name}</div>
                      </div>

                      <div className="calculator__stepper">
                        <button
                          type="button"
                          className="calculator__stepper-btn"
                          onClick={() => handleQuantityChange(service.code, -1)}
                          disabled={qty <= 0}
                          aria-label={`Уменьшить количество: ${service.name}`}
                        >
                          <Minus size={16} />
                        </button>
                        <input
                          type="number"
                          min="0"
                          max="10000"
                          className="calculator__stepper-input"
                          aria-label={service.name}
                          value={qty === 0 ? '' : qty}
                          placeholder="0"
                          onWheel={(e) => e.currentTarget.blur()}
                          onChange={(e) => handleQuantityInput(service.code, e.target.value)}
                        />
                        <button
                          type="button"
                          className="calculator__stepper-btn"
                          onClick={() => handleQuantityChange(service.code, 1)}
                          disabled={qty >= 10000}
                          aria-label={`Увеличить количество: ${service.name}`}
                        >
                          <Plus size={16} />
                        </button>
                      </div>
                    </div>
                  )
                })}
              </div>
            </div>

            <details className="calculator__how-it-works">
              <summary className="calculator__how-it-works-summary">
                <span>Как производятся расчёты</span>
                <ChevronDown size={16} className="calculator__how-it-works-arrow" />
              </summary>
              <div className="calculator__how-it-works-content">
                <p>
                  Сравниваем расходы за 30 дней с подпиской и без неё. На одну операцию
                  действует одна скидка. Цены услуг расчётные, фактическая стоимость может отличаться.
                </p>
              </div>
            </details>
          </div>

          {/* RIGHT COLUMN: Results & Verdict */}
          <div className="calculator__results-col" role="region" aria-label="Результаты расчёта">
            {!hasServices && !exceedsShipments && (
              <div className="calculator__placeholder-card">
                <div className="calculator__placeholder-icon">
                  <CalculatorIcon size={22} aria-hidden="true" />
                </div>
                <h2 className="calculator__placeholder-title">Оцените вашу выгоду</h2>
                <p className="calculator__placeholder-text">
                  Укажите примерный объём почтовых услуг за месяц или выберите готовый пресет слева — мы сразу покажем чистую выгоду и подходящий тариф
                </p>
              </div>
            )}

            {hasServices && quote.isFetching && (
              <div className="calculator__fetching-indicator" role="status">
                <div className="calculator__spinner-sm" />
                <span>Пересчитываем выгоду…</span>
              </div>
            )}

            {result && !recommendedPlan && (
              <div className="calculator__verdict-card">
                <div className="calculator__verdict-header">
                  <CheckCircle2 size={18} className="calculator__verdict-icon" />
                  <span className="calculator__verdict-title">Честный вердикт</span>
                </div>
                <p className="calculator__verdict-text">
                  При этих условиях подписка не окупается.
                </p>
                {result.hint && (
                  <p className="calculator__verdict-text">
                    Если вы и так планируете отправить {result.hint.shipments} посылки за 30 дней,
                    тариф «{result.hint.name}» сэкономит {formatMoney(result.hint.net_savings_kopecks)}.
                  </p>
                )}
              </div>
            )}

            {result && recommendedPlan && (
              <div className="calculator__explanation-card">
                <Sparkles size={18} className="calculator__explanation-icon" />
                <p className="calculator__explanation-text">
                  Наибольшая чистая экономия — с тарифом «{recommendedPlan.name}» ({formatNetAmount(recommendedPlan.net_savings_kopecks)}).
                </p>
              </div>
            )}

            {result && (
              <div className="calculator__plans-list">
                <p>Расходы без подписки: {formatMoney(result.without_subscription_kopecks)}.</p>
                {displayedPlans.map((plan) => (
                  <ResultCard
                    key={plan.code}
                    plan={plan}
                    recommended={plan.code === recommendedCode}
                    seats={seats}
                    categoryNames={categoryNames}
                    familyNote={isSingleB2C && plan.code === 'family' ? 'Для семьи до 5 человек' : undefined}
                    onSelect={onSelect}
                  />
                ))}
              </div>
            )}
          </div>
        </div>
      )}
    </div>
  )

  if (embedded) {
    return (
      <section className="calculator calculator--embedded" aria-labelledby="calculator-title">
        <header className="calculator__page-header">
          <div className="calculator__page-badge">
            <Sparkles size={13} />
            <span>ТАРИФНЫЙ КАЛЬКУЛЯТОР</span>
          </div>
          <Title id="calculator-title" className="calculator__title">
            Калькулятор выгоды
          </Title>
          <p className="calculator__desc">
            Укажите привычный объём отправлений и услуг в месяц — сервис рассчитает чистую экономию по актуальным тарифам.
          </p>
        </header>
        {calculatorBody}
      </section>
    )
  }

  return (
    <div className="calculator-root">
      <Header />
      <main className="calculator-page" aria-labelledby="calculator-title">
        <section className="calculator-band calculator-band--white">
          <div className="calculator-wrap">
            <header className="calculator__page-header">
              <div className="calculator__page-badge">
                <Sparkles size={13} />
                <span>ТАРИФНЫЙ КАЛЬКУЛЯТОР</span>
              </div>
              <Title id="calculator-title" className="calculator__title">
                Калькулятор выгоды
              </Title>
              <p className="calculator__desc">
                Укажите привычный объём отправлений и услуг в месяц, чтобы увидеть честную экономию по тарифам «Старт», «Премиум», «Семья» и «Бизнес».
              </p>
            </header>
          </div>
        </section>

        <section className="calculator-band calculator-band--gray calculator-workspace">
          <div className="calculator-wrap">{calculatorBody}</div>
        </section>
      </main>

      <footer className="calculator__footer">
        <div className="calculator-wrap calculator__footer-inner">
          <div className="calculator__footer-brand">
            <Link to="/" className="calculator__footer-logo" aria-label="Почта Премиум — на главную">
              <Logo />
            </Link>
            <p className="calculator__footer-caption">
              Демонстрационный прототип «Почта Премиум» · Расчёты основаны на допущениях проекта.
            </p>
          </div>
          <nav className="calculator__footer-links" aria-label="Навигация в подвале">
            <Link to="/">На главную</Link>
            <Link to="/#plans-title">Тарифы</Link>
            <Link to="/terms">Условия подписки</Link>
          </nav>
        </div>
      </footer>
    </div>
  )
}
