import { useEffect, useState } from 'react'
import { Link, useLocation } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import {
  Clock,
  Truck,
  PauseCircle,
  ShieldCheck,
  Gift,
  Building2,
  ChevronDown,
  CheckCircle2,
  Sparkles,
  ArrowRight,
} from 'lucide-react'
import Header from '../../components/Header/Header'
import PremiumParcel3D from '../../components/PremiumParcel3D/PremiumParcel3D'
import { loadPublicPlans, startVisit, track, type PublicPlan } from '../../api/demand'
import type { PlanBonus } from '../../api/subscription'
import Calculator from '../Calculator/Calculator'
import PreorderForm from './PreorderForm'
import './Landing.scss'

const money = (minor: number) =>
  (minor / 100).toLocaleString('ru-RU', {
    style: 'currency',
    currency: 'RUB',
    maximumFractionDigits: 2,
    minimumFractionDigits: 0,
  })

function limits(bonus: PlanBonus) {
  const details = bonus.details
  if (details.pending_terms) return 'Условия уточняются'
  return (
    [
      details.percent !== null && `${details.percent}%`,
      details.monthly_limit !== null && `до ${details.monthly_limit} раз/мес.`,
      details.monthly_cap_minor !== null && `до ${money(details.monthly_cap_minor)}/мес.`,
      details.extra_days !== null && `+${details.extra_days} дн.`,
      details.free_calls !== undefined && `${details.free_calls} бесплатно/мес.`,
      details.discount_after_free_calls !== undefined && `скидка ${details.discount_after_free_calls}%`,
    ]
      .filter(Boolean)
      .join(' · ') || 'Условия в описании'
  )
}

function getPlanHighlight(code: string): string {
  switch (code) {
    case 'standard':
      return 'Приоритет в очереди и +7 дней хранения'
    case 'pro':
      return 'Скидка 10% на отправку + курьер за полцены'
    case 'ultra':
      return 'Скидка 20%, 3 курьера и семейный доступ'
    case 'business':
      return 'Партионный приём, единый счёт и лимиты'
    default:
      return 'Выгодные условия обслуживания'
  }
}

/* ========================================================================
   Fallback static tariff grid — renders if backend has not yet been updated
   to serve all 4 plans. Maps to valid plan_id from API for preorder.
   ======================================================================== */
interface StaticTariff {
  code: string
  name: string
  price_label: string
  highlight: string
  features: string[]
  badge?: string
  isBusiness?: boolean
}

const STATIC_TARIFFS: StaticTariff[] = [
  {
    code: 'standard',
    name: 'Старт',
    price_label: '29 ₽ / мес.',
    highlight: '1 из 6 категорий, базовый бюджет 15 ₽ + доп. 45 ₽',
    features: ['Приоритет в очереди', '+7 дней хранения', 'Базовый пакет скидок'],
  },
  {
    code: 'pro',
    name: 'Премиум',
    price_label: '99 ₽ / мес.',
    highlight: '2 из 6 категорий, база 55 ₽ + доп. 145 ₽',
    features: ['Скидка 10% на отправку', 'Курьер за полцены', 'Расширенное хранение'],
    badge: 'ВЫБОР ПОЛЬЗОВАТЕЛЕЙ',
  },
  {
    code: 'ultra',
    name: 'Семья',
    price_label: '169 ₽ / мес.',
    highlight: 'До 5 человек, 3 из 6 категорий, база 95 ₽ + доп. 255 ₽',
    features: ['До 5 человек', 'Скидка 20% на отправку', '3 курьера в месяц'],
  },
  {
    code: 'business',
    name: 'Бизнес',
    price_label: '1 250 ₽ / мес.',
    highlight: 'До 5 сотрудников + бесплатный бухгалтер, 3 из 5 категорий',
    features: ['До 5 сотрудников', 'Единый счёт и акты', 'База 740 ₽ + доп. 1 760 ₽'],
    badge: 'B2B РЕШЕНИЕ',
    isBusiness: true,
  },
]

function PlanDetails({
  plan,
  hypothesis,
  isRecommended,
  onSelect,
}: {
  plan: PublicPlan
  hypothesis?: number
  isRecommended?: boolean
  onSelect: (code: string) => void
}) {
  const price = hypothesis ?? plan.price_minor
  const highlight = getPlanHighlight(plan.code)
  const topBonuses = plan.bonuses.slice(0, 3)

  return (
    <article className={`landing__plan-card${isRecommended ? ' is-recommended' : ''}`}>
      {isRecommended && <div className="landing__plan-badge">ВЫБОР ПОЛЬЗОВАТЕЛЕЙ</div>}
      {plan.code === 'business' && <div className="landing__plan-badge landing__plan-badge--corp">B2B РЕШЕНИЕ</div>}

      <div className="landing__plan-header">
        <h3 className="landing__plan-title">{plan.name}</h3>
        <p className="landing__plan-highlight">{highlight}</p>
      </div>

      <div className="landing__plan-pricing">
        <span className="landing__plan-amount">{money(price)}</span>
        <span className="landing__plan-period">/ месяц</span>
      </div>

      {hypothesis !== undefined && (
        <p className="landing__plan-hypothesis">
          Тариф оценки спроса. В кабинете — {money(plan.price_minor)}/мес.
        </p>
      )}

      {plan.is_assumption && (
        <span className="landing__assumption-tag" title="Условия являются расчетной гипотезой">
          Расчётное допущение
        </span>
      )}

      {plan.code === 'business' && plan.seats_included !== null && (
        <div className="landing__plan-seats">
          До <strong>{plan.seats_included}</strong> сотрудников в пакете.
          {plan.extra_seat_price_minor !== null && (
            <span> Доп. место — {money(plan.extra_seat_price_minor)}/мес.</span>
          )}
        </div>
      )}

      <ul className="landing__plan-summary-list">
        {topBonuses.map((bonus) => (
          <li key={bonus.id} className="landing__plan-summary-item">
            <CheckCircle2 size={16} className="landing__check-icon" />
            <span>
              <strong>{bonus.name}</strong>: {limits(bonus)}
            </span>
          </li>
        ))}
      </ul>

      <a
        className={`landing__button ${isRecommended ? 'landing__button--primary' : 'landing__button--secondary'}`}
        href="#preorder"
        onClick={() => onSelect(plan.code)}
      >
        Выбрать {plan.name}
      </a>

      <details className="landing__plan-details">
        <summary>
          <span>Все бонусы и лимиты ({plan.bonuses.length})</span>
          <ChevronDown size={16} className="landing__details-arrow" />
        </summary>
        <ul className="landing__details-list">
          {plan.bonuses.map((bonus) => (
            <li key={bonus.id} className="landing__details-item">
              <div className="landing__details-row">
                <span className="landing__details-name">{bonus.name}</span>
                <span className="landing__details-limit">{limits(bonus)}</span>
              </div>
              {bonus.exclusions && <p className="landing__details-exclusions">{bonus.exclusions}</p>}
            </li>
          ))}
        </ul>
        {!plan.bonuses.length && <p className="landing__details-empty">Список бонусов формируется.</p>}
      </details>
    </article>
  )
}

/* Static tariff card — used when backend doesn't serve all 4 plans yet */
function StaticPlanCard({
  tariff,
  isRecommended,
  onSelect,
}: {
  tariff: StaticTariff
  isRecommended?: boolean
  onSelect: (code: string) => void
}) {
  return (
    <article className={`landing__plan-card${isRecommended ? ' is-recommended' : ''}`}>
      {tariff.badge && (
        <div className={`landing__plan-badge${tariff.isBusiness ? ' landing__plan-badge--corp' : ''}`}>
          {tariff.badge}
        </div>
      )}

      <div className="landing__plan-header">
        <h3 className="landing__plan-title">{tariff.name}</h3>
        <p className="landing__plan-highlight">{tariff.highlight}</p>
      </div>

      <div className="landing__plan-pricing">
        <span className="landing__plan-amount">{tariff.price_label.split(' /')[0]}</span>
        <span className="landing__plan-period">/ месяц</span>
      </div>

      <ul className="landing__plan-summary-list">
        {tariff.features.map((f) => (
          <li key={f} className="landing__plan-summary-item">
            <CheckCircle2 size={16} className="landing__check-icon" />
            <span>{f}</span>
          </li>
        ))}
      </ul>

      <a
        className={`landing__button ${isRecommended ? 'landing__button--primary' : 'landing__button--secondary'}`}
        href="#preorder"
        onClick={() => onSelect(tariff.code)}
      >
        Выбрать {tariff.name}
      </a>
    </article>
  )
}

const quickFeatures = [
  {
    id: 'green-hours',
    icon: Clock,
    title: 'Зелёные часы',
    short: 'Выгода до 20% в часы низкой загрузки',
  },
  {
    id: 'courier-stack',
    icon: Truck,
    title: '1 курьер на стопку',
    short: 'Одна доставка на всю стопку со скидкой 20%',
  },
  {
    id: 'smart-pause',
    icon: PauseCircle,
    title: 'Умная автопауза',
    short: 'Заморозка подписки на время отпуска',
  },
  {
    id: 'postal-shield',
    icon: ShieldCheck,
    title: 'Почтовый Щит',
    short: 'До +30 дней хранения и приоритет',
  },
  {
    id: 'partners-boost',
    icon: Gift,
    title: 'Партнёры ×',
    short: 'Скидки и кешбэк в экосистеме',
  },
  {
    id: 'b2b-autopilot',
    icon: Building2,
    title: 'B2B-автопилот',
    short: 'Единый счёт, акты и гибкие лимиты',
  },
]

export default function Landing() {
  const { search, hash } = useLocation()
  const [plan, setPlan] = useState('')
  const [audience, setAudience] = useState<'individual' | 'business'>('individual')
  const [activeFeature, setActiveFeature] = useState<string | null>(null)

  const visit = useQuery({
    queryKey: ['demand-visit', search],
    queryFn: () => startVisit(search),
    retry: false,
    staleTime: 5 * 60 * 1000,
    refetchOnWindowFocus: false,
  })

  const catalog = useQuery({
    queryKey: ['demand-plans'],
    queryFn: ({ signal }) => loadPublicPlans(signal),
    retry: false,
  })

  useEffect(() => {
    if (hash === '#plans-title') {
      document.getElementById('plans-title')?.scrollIntoView({ behavior: 'smooth' })
    }
  }, [hash])

  const plans = catalog.data?.items ?? []
  const personal = plans.filter((item) => item.code !== 'business')
  const business = plans.find((item) => item.code === 'business')
  const bonuses = new Map(personal.flatMap((item) => item.bonuses.map((bonus) => [bonus.code, bonus.name] as const)))

  // Check if backend serves all 4 expected plans
  const hasAllFourPlans = plans.length >= 4

  // Build valid plan codes from API for safe mapping
  const validCodes = new Set(plans.map((p) => p.code))

  const emit = (event: 'plan_select' | 'cta_click', code?: string) => {
    if (visit.data) track(event, code)
    else if (visit.isPending) {
      void visit
        .refetch({ cancelRefetch: false })
        .then((result) => {
          if (result.data) track(event, code)
        })
        .catch(() => undefined)
    }
  }

  const select = (code: string) => {
    // fallback until backend updates plans — map to valid API code
    const safeCode = validCodes.has(code) ? code : (plans[0]?.code ?? code)
    setPlan(safeCode)
    if (safeCode) emit('plan_select', safeCode)
  }

  const choose = (code: string) => {
    select(code)
    emit('cta_click', code)
  }

  return (
    <div className="landing-root">
      <a href="#main" className="landing__skip">
        К основному содержанию
      </a>
      <Header />

      <main id="main" className="landing" tabIndex={-1}>
        {/* PREMIUM HERO SECTION — Brand Blue */}
        <section className="landing__hero-wrapper">
          <div className="landing__hero-container">
            <div className="landing__hero-header-row">
              <div className="landing__hero-badge">
                <Sparkles size={14} className="landing__hero-badge-icon" />
                <span>ПОДПИСКА ПОЧТЫ РОССИИ</span>
              </div>

              {/* Context Switcher */}
              <div className="landing__hero-tabs" role="tablist" aria-label="Категория подписки">
                <button
                  type="button"
                  role="tab"
                  aria-selected={audience === 'individual'}
                  className={`landing__hero-tab${audience === 'individual' ? ' is-active' : ''}`}
                  onClick={() => setAudience('individual')}
                >
                  Частным лицам
                </button>
                <button
                  type="button"
                  role="tab"
                  aria-selected={audience === 'business'}
                  className={`landing__hero-tab${audience === 'business' ? ' is-active' : ''}`}
                  onClick={() => setAudience('business')}
                >
                  Для бизнеса
                </button>
              </div>
            </div>

            <div className="landing__hero-grid">
              <div className="landing__hero-content">
                <h1 className="landing__hero-title">
                  {audience === 'individual' ? (
                    <>
                      Сервис высшего разряда <br />
                      <span className="landing__hero-title-accent">для посылок и писем</span>
                    </>
                  ) : (
                    <>
                      Корпоративная логистика <br />
                      <span className="landing__hero-title-accent">на автопилоте компании</span>
                    </>
                  )}
                </h1>

                <p className="landing__hero-subtitle">
                  {audience === 'individual'
                    ? 'Приоритет в очереди без ожидания, скидки на отправку до 20% и расширенное хранение от 29 ₽/мес.'
                    : 'Единый счёт раз в месяц, партионный приём без очередей, персональные лимиты сотрудников и API.'}
                </p>

                <div className="landing__hero-actions">
                  <Link
                    className="landing__button landing__button--hero-primary"
                    to={audience === 'individual' ? '/calculator' : '/calculator?audience=b2b'}
                    onClick={() => emit('cta_click')}
                  >
                    <span>Рассчитать выгоду</span>
                    <ArrowRight size={16} />
                  </Link>
                  <a
                    className="landing__button landing__button--hero-ghost"
                    href={audience === 'individual' ? '#plans-title' : '#business-title'}
                    onClick={() => emit('cta_click')}
                  >
                    Тарифы и условия
                  </a>
                </div>
              </div>

              {/* Premium 3D Parcel instead of VIP card */}
              <div className="landing__hero-card-col">
                <PremiumParcel3D />
              </div>
            </div>
          </div>
        </section>

        {/* QUICK ACCESS BAR */}
        <div className="landing__wrap">
          <section className="landing__quick-bar" aria-label="Ключевые преимущества">
            <div className="landing__quick-grid">
              {quickFeatures.map((item) => {
                const Icon = item.icon
                const isActive = activeFeature === item.id
                return (
                  <button
                    key={item.id}
                    type="button"
                    className={`landing__quick-item${isActive ? ' is-active' : ''}`}
                    onClick={() => setActiveFeature(isActive ? null : item.id)}
                    title={item.short}
                  >
                    <div className="landing__quick-icon-wrap">
                      <Icon size={22} />
                    </div>
                    <span className="landing__quick-title">{item.title}</span>
                    <span className="landing__quick-hint">{item.short}</span>
                  </button>
                )
              })}
            </div>
          </section>
        </div>

        {/* TARIFFS SECTION — Full 4-plan grid */}
        <section className="landing__plans-section" aria-labelledby="plans-title">
          <div className="landing__wrap">
            <div className="landing__section-header">
              <h2 id="plans-title">Тарифная линейка</h2>
              <p className="landing__section-desc">
                Прозрачные условия без скрытых списаний. Параметры и лимиты действуют в рамках демонстрационной модели.
              </p>
            </div>

            {catalog.isPending && (
              <div className="landing__loading" role="status">
                Загружаем тарифную линейку…
              </div>
            )}

            {catalog.isError && (
              <p className="landing__error" role="alert">
                Не удалось загрузить тарифы.{' '}
                <button type="button" onClick={() => void catalog.refetch()}>
                  Повторить попытку
                </button>
              </p>
            )}

            {/* If backend serves all 4 plans — render from API data */}
            {hasAllFourPlans && (
              <>
                <div className="landing__plans-grid landing__plans-grid--four">
                  {plans.map((item) => (
                    <PlanDetails
                      key={item.code}
                      plan={item}
                      isRecommended={item.code === 'pro'}
                      hypothesis={item.code === 'standard' ? visit.data?.standard_price_minor : undefined}
                      onSelect={choose}
                    />
                  ))}
                </div>

                {/* COMPARISON TABLE */}
                <div
                  className="landing__table-wrapper"
                  tabIndex={0}
                  role="region"
                  aria-label="Сравнение тарифов"
                >
                  <table className="landing__table">
                    <caption>Сводная таблица бонусов и лимитов</caption>
                    <thead>
                      <tr>
                        <th scope="col">Опция / Услуга</th>
                        {plans.map((item) => (
                          <th key={item.code} scope="col">
                            {item.name}
                          </th>
                        ))}
                      </tr>
                    </thead>
                    <tbody>
                      <tr>
                        <th scope="row">Стоимость подписки</th>
                        {plans.map((item) => (
                          <td key={item.code} className="landing__table-price">
                            {money(item.price_minor)}
                            <small>/мес.</small>
                          </td>
                        ))}
                      </tr>
                      <tr>
                        <th scope="row">Пробный период</th>
                        {plans.map((item) => (
                          <td key={item.code}>
                            {item.trial_days ? `${item.trial_days} дней` : 'Без триала'}
                          </td>
                        ))}
                      </tr>
                      {Array.from(bonuses, ([code, name]) => (
                        <tr key={code}>
                          <th scope="row">{name}</th>
                          {plans.map((item) => {
                            const bonus = item.bonuses.find((value) => value.code === code)
                            return <td key={item.code}>{bonus ? limits(bonus) : '—'}</td>
                          })}
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </>
            )}

            {/* Fallback: backend still serves <4 plans — static 4-card grid */}
            {catalog.data && !hasAllFourPlans && (
              <div className="landing__plans-grid landing__plans-grid--four">
                {STATIC_TARIFFS.map((tariff) => (
                  <StaticPlanCard
                    key={tariff.code}
                    tariff={tariff}
                    isRecommended={tariff.code === 'pro'}
                    onSelect={choose}
                  />
                ))}
              </div>
            )}
          </div>
        </section>

        {/* STEPS HOW IT WORKS */}
        <section className="landing__wrap landing__steps-section">
          <div className="landing__section-header">
            <h2>Как подключить и пользоваться</h2>
            <p className="landing__section-desc">Три простых шага к премиальному обслуживанию</p>
          </div>
          <div className="landing__steps-grid">
            <div className="landing__step-card">
              <span className="landing__step-num">01</span>
              <h3>Выберите тариф</h3>
              <p>Оцените свой объём посылок и рассчитайте чистую выгоду в калькуляторе.</p>
            </div>
            <div className="landing__step-card">
              <span className="landing__step-num">02</span>
              <h3>Подтвердите условия</h3>
              <p>Оставьте предзапись или подключите демо-доступ в личном кабинете.</p>
            </div>
            <div className="landing__step-card">
              <span className="landing__step-num">03</span>
              <h3>Пользуйтесь выгодой</h3>
              <p>Приоритетная запись и скидки активируются мгновенно без походов в отделение.</p>
            </div>
          </div>
          <div className="landing__steps-cta">
            <Link
              to="/auth/login?return=subscription"
              className="landing__link-action"
              onClick={() => emit('cta_click')}
            >
              <span>Посмотреть условия бесплатного пробного периода</span>
              <ArrowRight size={16} />
            </Link>
          </div>
        </section>

        {/* CALCULATOR EMBED */}
        <div id="savings" className="landing__calc-wrapper">
          <div className="landing__wrap">
            <Calculator embedded ready={!visit.isPending} onSelect={choose} />
          </div>
        </div>

        {/* FAQ SECTION */}
        <section className="landing__wrap landing__faq-section">
          <div className="landing__section-header">
            <h2>Частые вопросы</h2>
            <p className="landing__section-desc">Всё об оплате, отмене и доступе к сервисам</p>
          </div>

          <div className="landing__faq-list">
            <details className="landing__faq-item">
              <summary className="landing__faq-summary">
                <span>Сколько стоит подписка и как происходит списание?</span>
                <ChevronDown size={18} className="landing__faq-arrow" />
              </summary>
              <div className="landing__faq-content">
                <p>
                  В рамках демонстрационного стенда списания имитируются ежемесячно. Стоимость
                  зависит от выбранного тарифа (от 29 до 169 ₽ для физлиц, 1 250 ₽ для юрлиц) и
                  всегда фиксируется до оформления.
                </p>
              </div>
            </details>

            <details className="landing__faq-item">
              <summary className="landing__faq-summary">
                <span>Будут ли списания после заполнения предзаписи?</span>
                <ChevronDown size={18} className="landing__faq-arrow" />
              </summary>
              <div className="landing__faq-content">
                <p>
                  Нет. Форма предзаписи лишь регистрирует интерес к тарифу и фиксирует персональные
                  условия. Реальная подписка оформляется только после входа в личный кабинет.
                </p>
              </div>
            </details>

            <details className="landing__faq-item">
              <summary className="landing__faq-summary">
                <span>Как поставить подписку на паузу или отменить её?</span>
                <ChevronDown size={18} className="landing__faq-arrow" />
              </summary>
              <div className="landing__faq-content">
                <p>
                  В кабинете в разделе «Подписка» вы можете в 1 клик приостановить продление или
                  отменить подписку. Все оплаченные преимущества сохраняются до конца расчётного периода.
                </p>
              </div>
            </details>
          </div>
        </section>

        {/* PREORDER FORM */}
        <div className="landing__wrap">
          {visit.isError && (
            <p className="landing__error" role="alert">
              Не удалось загрузить параметры предзаписи.{' '}
              <button type="button" onClick={() => void visit.refetch()}>
                Повторить попытку
              </button>
            </p>
          )}
          <PreorderForm
            plans={plans}
            plan={plan}
            onPlan={select}
            version={visit.data?.consent_version}
          />
        </div>
      </main>

      <footer className="landing__footer">
        <div className="landing__wrap landing__footer-container">
          <div className="landing__footer-brand">
            <strong>ПОЧТА РОССИИ | Премиум</strong>
            <span>Прототип сервиса подписки и программы лояльности</span>
          </div>
          <div className="landing__footer-links">
            <Link to="/terms">Условия подписки и правовая информация</Link>
            <Link to="/terms#privacy">Политика обработки персональных данных</Link>
          </div>
        </div>
      </footer>
    </div>
  )
}
