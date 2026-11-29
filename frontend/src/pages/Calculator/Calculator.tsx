import { useDeferredValue, useMemo, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import {
  AlertCircle,
  ArrowRight,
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
import { fetchTariffs } from '../../api/economy'
import { readJson } from '../../api/http'
import {
  mergeTariffCatalog,
  resolveTariffSlug,
  type MergedTariff,
  type PreorderPlanCode,
  type TariffSlug,
} from '../../data/tariffs'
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

interface BonusSaving {
  code: string
  name: string
  amount_minor: number
  monthly_cap_minor: number | null
  monthly_count_limit: number | null
  is_assumption: boolean
}

interface Estimate {
  code: string
  name: string
  categories: string[]
  ordinary_savings_minor: number
  special_savings_minor: number
  subscription_price_minor: number
  net_savings_minor: number
  limits: {
    ordinary_limit_minor: number
    special_limit_minor: number
  }
}

interface Quote {
  plans: Estimate[]
  recommended_plan: string | null
  explanation: string
}

interface NormalizedPlan {
  slug: TariffSlug
  preorderCode: PreorderPlanCode
  name: string
  priceMinor: number
  totalMinor: number
  netMinor: number
  paybackDays: number | null
  bonuses: BonusSaving[]
  seats: number
  isBusiness: boolean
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
      protection: 0,
      storage: 0,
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
      protection: 0,
      storage: 0,
      return: 0,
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
      protection: 1,
      storage: 0,
      return: 0,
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
      protection: 0,
      storage: 0,
      return: 0,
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
      protection: 0,
      storage: 0,
      return: 0,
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
      protection: 0,
      storage: 0,
      return: 0,
    },
  },
]

const B2C_PLAN_ORDER: TariffSlug[] = ['start', 'premium', 'family']
const B2B_PLAN_ORDER: TariffSlug[] = ['business']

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

function normalizePlans(
  rawPlans: Estimate[],
  mergedCatalog: MergedTariff[],
  audience: 'b2c' | 'b2b',
  seats: number,
  recommendedCode: string | null
): { plans: NormalizedPlan[]; recommendedSlug: TariffSlug | null } {
  const catalogBySlug = new Map(mergedCatalog.map((item) => [item.slug, item]))
  const bySlug = new Map<TariffSlug, NormalizedPlan>()

  for (const raw of rawPlans) {
    const slug = resolveTariffSlug(raw.code)
    if (!slug) continue
    const meta = catalogBySlug.get(slug)
    if (!meta) continue

    const isBusiness = slug === 'business'
    const priceMinor = raw.subscription_price_minor
    const totalMinor = raw.ordinary_savings_minor + raw.special_savings_minor
    const netMinor = raw.net_savings_minor
    const paybackDays =
      totalMinor > 0 && priceMinor <= totalMinor
        ? Math.max(1, Math.round((30 * priceMinor) / totalMinor))
        : null
    const categories = Array.isArray(raw.categories) ? raw.categories : []
    const bonuses: BonusSaving[] = [
      {
        code: 'ordinary',
        name: categories.length ? `Обычные скидки: ${categories.join(', ')}` : 'Обычные скидки',
        amount_minor: raw.ordinary_savings_minor,
        monthly_cap_minor: raw.limits.ordinary_limit_minor,
        monthly_count_limit: null,
        is_assumption: true,
      },
      {
        code: 'special',
        name: 'Специальные скидки',
        amount_minor: raw.special_savings_minor,
        monthly_cap_minor: raw.limits.special_limit_minor,
        monthly_count_limit: null,
        is_assumption: true,
      },
    ]

    bySlug.set(slug, {
      slug,
      preorderCode: meta.preorderCode,
      name: raw.name,
      priceMinor,
      totalMinor,
      netMinor,
      paybackDays,
      bonuses,
      seats: isBusiness ? seats : meta.includedSeats,
      isBusiness,
    })
  }

  const order = audience === 'b2b' ? B2B_PLAN_ORDER : B2C_PLAN_ORDER
  const plans = order
    .map((slug) => bySlug.get(slug))
    .filter((item): item is NormalizedPlan => Boolean(item))

  const recommendedSlug = recommendedCode ? resolveTariffSlug(recommendedCode) : null

  return {
    plans,
    recommendedSlug: recommendedSlug && plans.some((plan) => plan.slug === recommendedSlug) ? recommendedSlug : null,
  }
}

function ResultCard({
  plan,
  recommended,
  onSelect,
}: {
  plan: NormalizedPlan
  recommended: boolean
  onSelect?: (plan: string) => void
}) {
  const isPositive = plan.netMinor > 0

  const connectHref = plan.isBusiness
    ? `/business/subscription/versioned?plan=${plan.slug}&seats=${plan.seats}`
    : `/profile/subscription/versioned?plan=${plan.slug}`

  return (
    <article
      className={`calculator__plan-card${recommended ? ' is-recommended' : ''}${isPositive ? ' is-profitable' : ''}`}
    >
      <div className="calculator__plan-header">
        <h3 className="calculator__plan-name">{plan.name}</h3>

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
          {formatNetAmount(plan.netMinor)}
        </div>
        <div className="calculator__net-sub">
          {isPositive
            ? 'чистая экономия после оплаты подписки'
            : 'чистый итог после оплаты подписки'}
        </div>
      </div>

      <div className="calculator__metrics-table">
        <div className="calculator__metric-row">
          <span className="calculator__metric-label">Экономия по бонусам</span>
          <span className="calculator__metric-val font-semibold">{formatMoney(plan.totalMinor)}</span>
        </div>
        <div className="calculator__metric-row">
          <span className="calculator__metric-label">Подписка</span>
          <span className="calculator__metric-val">
            {formatMoney(plan.priceMinor)} / мес
            {plan.isBusiness && plan.seats > 5 ? ` (${plan.seats} мест)` : ''}
          </span>
        </div>
        <div className="calculator__metric-row">
          <span className="calculator__metric-label">Окупаемость</span>
          <span className="calculator__metric-val">
            {plan.paybackDays !== null ? `${plan.paybackDays} дн.` : 'Не окупается'}
          </span>
        </div>
      </div>

      <details className="calculator__bonus-accordion">
        <summary className="calculator__accordion-summary">
          <span>Разбивка по бонусам ({plan.bonuses.length})</span>
          <ChevronDown size={16} className="calculator__accordion-arrow" />
        </summary>
        <ul className="calculator__bonus-list">
          {plan.bonuses.map((bonus) => (
            <li key={bonus.code} className="calculator__bonus-item">
              <span className="calculator__bonus-item-title">{bonus.name}</span>
              <div className="calculator__bonus-item-val">
                <span className="font-semibold">{formatMoney(bonus.amount_minor)}</span>
                {bonus.monthly_cap_minor !== null && (
                  <span className="calculator__bonus-cap">лимит {formatMoney(bonus.monthly_cap_minor)}</span>
                )}
                {bonus.monthly_count_limit !== null && (
                  <span className="calculator__bonus-cap">до {bonus.monthly_count_limit} шт.</span>
                )}
              </div>
            </li>
          ))}
        </ul>
      </details>

      <div className="calculator__action-row">
        {onSelect ? (
          <button
            type="button"
            className="calculator__btn calculator__btn--primary"
            onClick={() => onSelect(plan.preorderCode)}
          >
            Подключить
          </button>
        ) : (
          <Link to={connectHref} className="calculator__btn calculator__btn--primary">
            Подключить
          </Link>
        )}

        <Link to={`/plans/${plan.slug}`} className="calculator__btn calculator__btn--secondary">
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
  const path = '/demand/calc'
  const Title = embedded ? 'h2' : 'h1'

  const [audience, setAudience] = useState<'b2c' | 'b2b'>('b2c')
  const [seats, setSeats] = useState(5)
  const [quantities, setQuantities] = useState<Record<string, number>>({})
  const [activePreset, setActivePreset] = useState<string | null>(null)

  const deferred = useDeferredValue(quantities)

  const catalog = useQuery({
    queryKey: ['calculator-catalog', path, audience],
    queryFn: ({ signal }) => request<{ items: Service[] }>(`${path}/catalog?audience=${audience}`, { signal }),
    retry: false,
  })

  const versionedTariffs = useQuery({
    queryKey: ['versioned-tariffs'],
    queryFn: ({ signal }) => fetchTariffs(signal),
    retry: false,
  })

  const services = catalog.data?.items ?? []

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
          people_count: audience === 'b2b' ? seats : 1,
          quantities: Object.fromEntries(services.map(({ code }) => [code, deferred[code] ?? 0])),
        }),
      })
    },
    enabled: ready && Boolean(catalog.data?.items.length),
    retry: false,
  })

  const mergedTariffs = useMemo(
    () => mergeTariffCatalog(versionedTariffs.data?.items),
    [versionedTariffs.data?.items]
  )

  const normalized = useMemo(() => {
    if (!quote.data) return null
    return normalizePlans(
      Array.isArray(quote.data.plans) ? quote.data.plans : [],
      mergedTariffs,
      audience,
      seats,
      quote.data.recommended_plan
    )
  }, [quote.data, mergedTariffs, audience, seats])

  const error = catalog.error ?? quote.error
  const presets = audience === 'b2b' ? B2B_PRESETS : B2C_PRESETS
  const recommendedPlan = normalized?.plans.find((p) => p.slug === normalized.recommendedSlug)
  const hasProfitablePlan = Boolean(recommendedPlan)

  const handleAudienceChange = (newAudience: 'b2c' | 'b2b') => {
    setAudience(newAudience)
    setQuantities({})
    setActivePreset(null)
    if (newAudience === 'b2b') {
      setSeats(5)
    }
  }

  const applyPreset = (preset: Preset) => {
    setActivePreset(preset.id)
    if (preset.audience === 'b2b' && preset.seats) {
      setSeats(preset.seats)
    }

    const newQuantities: Record<string, number> = {}
    const available =
      catalog.data?.items.filter((s) => !s.audience || s.audience === preset.audience) ?? []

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
    if (isNaN(val)) return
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

      {catalog.data?.items.length === 0 && (
        <div className="calculator__empty-state">
          <p>Каталог услуг пока не содержит доступных позиций.</p>
        </div>
      )}

      {Boolean(catalog.data?.items.length) && (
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

              {audience === 'b2b' && (
                <div className="calculator__service-card calculator__service-card--seats">
                  <div className="calculator__service-info">
                    <div className="calculator__service-name">Количество сотрудников (мест)</div>
                    <div className="calculator__service-meta">
                      5 мест включено в «Бизнес», доп. место — 200 ₽/мес, бухгалтер бесплатно.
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
                      onChange={(e) => {
                        setActivePreset(null)
                        const v = parseInt(e.target.value, 10)
                        if (!isNaN(v)) setSeats(Math.max(1, Math.min(10000, v)))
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

              <div className="calculator__services-list">
                {services.map((service) => {
                  const qty = quantities[service.code] ?? 0
                  return (
                    <div key={service.code} className="calculator__service-card">
                      <div className="calculator__service-info">
                        <div className="calculator__service-name">{service.name}</div>
                        <div className="calculator__service-meta">
                          <span>{formatMoney(service.price_minor)} за ед.</span>
                        </div>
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
                  Суммируем скидки по каждой услуге в пределах месячных лимитов и возврат баллами (1 балл = 1 ₽),
                  затем вычитаем актуальную стоимость подписки и дополнительных мест. Базовые цены услуг, лимиты
                  и параметры скидок являются расчётными допущениями демонстрационного прототипа. Пробный период,
                  партнёрские предложения и экономия времени в очереди в денежный итог не включаются.
                </p>
              </div>
            </details>
          </div>

          {/* RIGHT COLUMN: Results & Verdict */}
          <div className="calculator__results-col" role="region" aria-label="Результаты расчёта">
            {quote.isFetching && (
              <div className="calculator__fetching-indicator" role="status">
                <div className="calculator__spinner-sm" />
                <span>Пересчитываем выгоду…</span>
              </div>
            )}

            {normalized && !hasProfitablePlan && (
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

            {normalized && recommendedPlan && (
              <div className="calculator__explanation-card">
                <Sparkles size={18} className="calculator__explanation-icon" />
                <p className="calculator__explanation-text">
                  Наибольшая чистая экономия — с тарифом «{recommendedPlan.name}» ({formatNetAmount(recommendedPlan.netMinor)}).
                </p>
              </div>
            )}

            {normalized && (
              <div className="calculator__plans-list">
                {normalized.plans.map((plan) => (
                  <ResultCard
                    key={plan.slug}
                    plan={plan}
                    recommended={plan.slug === normalized.recommendedSlug}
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
