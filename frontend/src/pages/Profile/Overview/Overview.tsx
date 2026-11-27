import { Link } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  ArrowRight,
  Calculator,
  Check,
  Clock,
  CreditCard,
  Layers,
  Package,
  ShieldCheck,
  Snowflake,
  Sparkles,
  TrendingUp,
  Truck,
  Users,
} from 'lucide-react'
import { loadSession } from '../../../api/auth'
import { fetchCategories, fetchTariffs } from '../../../api/economy'
import { readJson } from '../../../api/http'
import {
  changeSubscription,
  exchangeUnusedBudget,
  loadBenefits,
  loadFamily,
  loadPayments,
  loadPlans,
  loadSubscriptionCategories,
  loadSummary,
  loadUsage,
} from '../../../api/subscription'
import { formatRubles, mergeTariffCatalog, resolveTariffSlug, TARIFF_CATALOG } from '../../../data/tariffs'
import '../../../components/Button/Button.scss'
import CabinetSection from '../../shared/CabinetSection/CabinetSection'
import './Overview.scss'

interface CashbackOrder {
  id: number
  service: string
  spent_minor: number
  earned_minor: number
  refunded_at: string | null
}

interface CashbackOverview {
  balance_minor: number
  catalog: Array<{ code: string; name: string; price_minor: number }>
  history: CashbackOrder[]
}

const money = (minor: number) => (minor / 100).toLocaleString('ru-RU', { style: 'currency', currency: 'RUB' })
const formatDate = (value: string) => new Date(value).toLocaleDateString('ru-RU')

const STATUS_LABELS: Record<string, string> = {
  active: 'Активна',
  trial: 'Пробный период',
  paused: 'Заморожена',
  cancelled: 'Отменена',
  expired: 'Завершена',
  pending: 'Ожидает оплаты',
}

function resolveTariffDisplayName(planCode?: string, explicitName?: string, apiPlanName?: string): string {
  const slug = resolveTariffSlug(planCode)
  if (slug && TARIFF_CATALOG[slug]) {
    return TARIFF_CATALOG[slug].name
  }
  return explicitName || apiPlanName || 'Подписка'
}

const QUICK_ACTIONS = [
  {
    title: '1 курьер на стопку',
    subtitle: 'До 5 посылок за один приезд курьера',
    to: '/profile/bonuses',
    icon: Truck,
  },
  {
    title: 'Почтовый Щит',
    subtitle: 'Продление хранения и защита отправлений',
    to: '/profile/bonuses',
    icon: ShieldCheck,
  },
  {
    title: 'Зелёные часы',
    subtitle: 'Приоритетный визит в отделение без очереди',
    to: '/profile/bonuses',
    icon: Clock,
  },
  {
    title: 'Калькулятор выгоды',
    subtitle: 'Подберите оптимальный тариф под ваши посылки',
    to: '/calculator',
    icon: Calculator,
  },
]

export default function Overview() {
  const client = useQueryClient()
  const refresh = () => client.invalidateQueries({ queryKey: ['subscription'] })
  const pause = useMutation({ mutationFn: () => changeSubscription('pause'), onSuccess: refresh })
  const exchange = useMutation({ mutationFn: exchangeUnusedBudget, onSuccess: refresh })

  const session = useQuery({ queryKey: ['session'], queryFn: ({ signal }) => loadSession(signal), retry: false })
  const summary = useQuery({ queryKey: ['subscription', 'summary'], queryFn: ({ signal }) => loadSummary(signal), retry: false })
  const sub = summary.data?.subscription ?? null
  const savings = summary.data && 'saved_minor' in summary.data ? summary.data : undefined

  const versionedTariffs = useQuery({
    queryKey: ['versioned-tariffs'],
    queryFn: ({ signal }) => fetchTariffs(signal),
    retry: false,
  })
  const plans = useQuery({
    queryKey: ['plans'],
    queryFn: ({ signal }) => loadPlans(signal),
    enabled: Boolean(sub),
    retry: false,
  })
  const benefits = useQuery({
    queryKey: ['benefits'],
    queryFn: ({ signal }) => loadBenefits(signal),
    enabled: Boolean(sub),
    retry: false,
  })
  const categoriesSelection = useQuery({
    queryKey: ['subscription', 'categories'],
    queryFn: ({ signal }) => loadSubscriptionCategories(signal),
    enabled: Boolean(sub?.tariff_version && sub.status === 'active'),
    retry: false,
  })
  const categoriesCatalog = useQuery({
    queryKey: ['tariff-categories'],
    queryFn: ({ signal }) => fetchCategories(signal),
    enabled: Boolean(sub?.tariff_version),
    retry: false,
  })
  const family = useQuery({
    queryKey: ['subscription', 'family', session.data?.id],
    queryFn: ({ signal }) => loadFamily(signal),
    enabled: Boolean(session.data && (sub || savings)),
    retry: false,
  })
  const cashback = useQuery({
    queryKey: ['cashback', session.data?.id, 0],
    queryFn: async ({ signal }) => {
      const response = await fetch('/api/cashback', { signal })
      if (!response.ok) throw new Error('Не удалось загрузить заказы.')
      return readJson<CashbackOverview>(response)
    },
    enabled: Boolean(session.data && (sub || savings)),
    retry: false,
  })
  const recentUsage = useQuery({
    queryKey: ['usage', 'overview-recent'],
    queryFn: ({ signal }) => loadUsage(signal, new URLSearchParams({ limit: '3', offset: '0' })),
    enabled: Boolean(session.data && (sub || savings)),
    retry: false,
  })
  const recentPayments = useQuery({
    queryKey: ['payments', 'overview-recent'],
    queryFn: ({ signal }) => loadPayments(signal, new URLSearchParams({ limit: '3', offset: '0' })),
    enabled: Boolean(session.data && (sub || savings)),
    retry: false,
  })

  const plan = plans.data?.items.find((item) => item.code === sub?.plan_code)
  const b2cTariffs = mergeTariffCatalog(versionedTariffs.data?.items).filter((item) => !item.isBusiness)
  const subSlug = resolveTariffSlug(sub?.plan_code)
  const subCatalogMeta = subSlug ? TARIFF_CATALOG[subSlug] : undefined
  const isFamilyPlan =
    sub?.plan_code === 'family' ||
    sub?.plan_code === 'ultra' ||
    Boolean(family.data?.active) ||
    Boolean(family.data && family.data.owner_id > 0)

  const categoryNameMap = new Map(categoriesCatalog.data?.items.map((c) => [c.code, c.name]) ?? [])
  const currentCategories = categoriesSelection.data?.current ?? []
  const nextCategories = categoriesSelection.data?.next ?? null

  const baseRemaining = savings?.base_budget_remaining_minor ?? null
  const extraRemaining = savings?.extra_budget_remaining_minor ?? null
  const baseTotal = subCatalogMeta && baseRemaining !== null ? Math.max(subCatalogMeta.baseBudgetKopecks, baseRemaining) : 0
  const extraTotal = subCatalogMeta && extraRemaining !== null ? Math.max(subCatalogMeta.extraBudgetKopecks, extraRemaining) : 0
  const hasBudgetProgress = baseRemaining !== null && extraRemaining !== null && baseTotal > 0

  const isLoading = summary.isPending || (Boolean(sub) && (plans.isPending || benefits.isPending))
  const hasError = summary.isError || plans.isError || benefits.isError

  const familyTotalSeats = subCatalogMeta?.includedSeats ?? 5
  const familyUsedSeats = family.data
    ? family.data.owner_id === session.data?.id
      ? 1 + family.data.members.length
      : family.data.owner_id > 0
        ? 1
        : 0
    : 1

  const recentEvents = [
    ...(recentPayments.data?.items.map((item) => ({
      id: `pay-${item.id}`,
      title: item.kind === 'credit' ? 'Возврат по подписке' : 'Оплата подписки',
      subtitle: item.status === 'success' ? 'Выполнено' : item.status === 'pending' ? 'В обработке' : 'Отклонён',
      amount: `${item.kind === 'credit' ? '+' : '−'}${money(item.amount_minor)}`,
      positive: item.kind === 'credit',
      date: item.created_at ?? '',
    })) ?? []),
    ...(recentUsage.data?.items.map((item) => ({
      id: `usage-${item.id}`,
      title: `Применён бонус · ${item.quantity} шт.`,
      subtitle: `Операция №${item.id}`,
      amount: item.saved_minor > 0 ? `+${money(item.saved_minor)}` : 'Учтено',
      positive: item.saved_minor > 0,
      date: item.occurred_at ?? '',
    })) ?? []),
  ]
    .sort((a, b) => (b.date ? Date.parse(b.date) : 0) - (a.date ? Date.parse(a.date) : 0))
    .slice(0, 3)

  const recentOrders = cashback.data?.history.slice(0, 3) ?? []
  const isPaused = Boolean(sub && (sub.status === 'paused' || Boolean(sub.pause_effective_at)))
  const heroStatusModifier = sub
    ? isPaused
      ? 'paused'
      : sub.status
    : family.data?.active
      ? 'active'
      : 'paused'
  const heroStatusLabel = sub
    ? isPaused
      ? sub.pause_until
        ? `Заморожена до ${formatDate(sub.pause_until)}`
        : 'Заморожена'
      : STATUS_LABELS[sub.status] ?? sub.status
    : family.data?.active
      ? 'Активна'
      : 'Заморожена'
  const isHeroPaused = heroStatusModifier === 'paused'

  return (
    <CabinetSection title="Обзор" description="Тариф, экономия и управление привилегиями">
      <div className="profile-overview">
        {isLoading && (
          <div className="profile-overview__loading" role="status">
            Загружаем данные кабинета…
          </div>
        )}

        {hasError && (
          <div className="cabinet-data__error profile-overview__error" role="alert">
            <span>Не удалось загрузить данные кабинета.</span>
            <button
              type="button"
              className="btn btn-outline sm"
              onClick={() => {
                if (summary.isError) void summary.refetch()
                if (plans.isError) void plans.refetch()
                if (benefits.isError) void benefits.refetch()
              }}
            >
              Повторить
            </button>
          </div>
        )}

        {/* СОСТОЯНИЕ A: ПОДПИСКА НЕ ПОДКЛЮЧЕНА */}
        {summary.isSuccess && !sub && !savings && (
          <div className="profile-overview__empty-state">
            <section className="profile-overview__hero-banner" aria-labelledby="connect-banner-title">
              <div className="profile-overview__hero-content">
                <span className="profile-overview__hero-badge">
                  <Sparkles size={14} aria-hidden="true" />
                  <span>Почта Премиум</span>
                </span>
                <h2 id="connect-banner-title">Подключите Почта Премиум</h2>
                <p>
                  Скидки на отправления, упаковку и курьера, приоритетное обслуживание без очереди и общий доступ для семьи от 29 ₽ в месяц.
                </p>
                <div className="profile-overview__hero-actions">
                  <Link to="/calculator" className="profile-overview__hero-btn profile-overview__hero-btn--white">
                    <Calculator size={16} aria-hidden="true" />
                    <span>Рассчитать выгоду</span>
                  </Link>
                  <Link to="/profile/subscription" className="profile-overview__hero-btn profile-overview__hero-btn--ghost">
                    <span>Выбрать тариф</span>
                    <ArrowRight size={16} aria-hidden="true" />
                  </Link>
                </div>
              </div>
            </section>

            <section className="profile-overview__tariffs-section" aria-label="Доступные тарифы">
              <div className="profile-overview__section-head">
                <h2>Актуальные тарифы для частных лиц</h2>
                <p>Выберите готовый тариф или сравните условия перед подключением</p>
              </div>
              <div className="profile-overview__tariffs-grid">
                {b2cTariffs.map((tariff) => (
                  <article
                    key={tariff.slug}
                    className={`profile-overview__tariff-card${tariff.isRecommended ? ' is-recommended' : ''}`}
                  >
                    {tariff.badge && <span className="profile-overview__tariff-badge">{tariff.badge}</span>}
                    <div className="profile-overview__tariff-head">
                      <h3>{tariff.name}</h3>
                      <p className="profile-overview__tariff-tagline">{tariff.tagline}</p>
                    </div>
                    <div className="profile-overview__tariff-price">
                      <strong>{formatRubles(tariff.priceKopecks)}</strong>
                      <span>/ мес.</span>
                    </div>
                    <ul className="profile-overview__tariff-features">
                      {tariff.landingFeatures.map((feature) => (
                        <li key={feature}>
                          <Check size={16} aria-hidden="true" />
                          <span>{feature}</span>
                        </li>
                      ))}
                    </ul>
                    <div className="profile-overview__tariff-actions">
                      <Link
                        to={`/profile/subscription/versioned?plan=${tariff.slug}`}
                        className="btn btn-blue sm"
                      >
                        Подключить
                      </Link>
                      <Link to={`/plans/${tariff.slug}`} className="profile-overview__more-link">
                        <span>Подробнее</span>
                        <ArrowRight size={15} aria-hidden="true" />
                      </Link>
                    </div>
                  </article>
                ))}
              </div>
            </section>
          </div>
        )}

        {/* СОСТОЯНИЕ B: ПОДПИСКА АКТИВНА / НА ПАУЗЕ / СЕМЕЙНЫЙ УЧАСТНИК */}
        {summary.isSuccess && (sub || savings) && (
          <div className="profile-overview__active-state">
            {/* Главная карточка тарифа */}
            <section
              className={`profile-overview__hero-card${isHeroPaused ? ' profile-overview__hero-card--paused' : ''}`}
              aria-label="Текущий тариф"
            >
              <div className="profile-overview__hero-card-top">
                <div>
                  <div className="profile-overview__hero-meta">
                    <span className="profile-overview__hero-pill">
                      {sub ? resolveTariffDisplayName(sub.plan_code, sub.tariff_name, plan?.name) : 'Семейная подписка'}
                    </span>
                    <span
                      className={`profile-overview__status-badge profile-overview__status-badge--${heroStatusModifier}`}
                    >
                      {isHeroPaused && <Snowflake size={13} aria-hidden="true" />}
                      <span>{heroStatusLabel}</span>
                    </span>
                  </div>
                  <h2 className="profile-overview__hero-title">
                    {sub ? resolveTariffDisplayName(sub.plan_code, sub.tariff_name, plan?.name) : 'Семейный доступ'}
                  </h2>
                  <p className="profile-overview__hero-subline">
                    {sub ? (
                      <>
                        <span>
                          {money(sub.price_minor_snapshot)} {sub.tariff_version ? 'за 30 дней' : 'в месяц'}
                        </span>
                        {sub.pause_until && <span> · Автовозобновление {formatDate(sub.pause_until)}</span>}
                        {!sub.pause_until && sub.pause_effective_at && (
                          <span> · Заморозка с {formatDate(sub.pause_effective_at)}</span>
                        )}
                        {!sub.pause_until && !sub.pause_effective_at && sub.access_until && (
                          <span> · {sub.auto_renew ? 'Следующее списание' : 'Доступ до'} {formatDate(sub.access_until)}</span>
                        )}
                      </>
                    ) : (
                      <span>Вы подключены к семейному тарифу как участник — скидки действуют без списаний с вашей карты.</span>
                    )}
                  </p>
                </div>

                <Link
                  to={sub ? '/profile/subscription' : '/profile/subscription?tab=family'}
                  className="profile-overview__hero-btn profile-overview__hero-btn--white"
                >
                  <span>Управлять подпиской</span>
                  <ArrowRight size={16} aria-hidden="true" />
                </Link>
              </div>

              {hasBudgetProgress && (
                <div className="profile-overview__budgets">
                  <div className="profile-overview__budget-item">
                    <div className="profile-overview__budget-row">
                      <span>Базовый бюджет выгоды</span>
                      <strong>
                        {money(baseRemaining)} из {money(baseTotal)}
                      </strong>
                    </div>
                    <div className="profile-overview__progress-track" aria-hidden="true">
                      <div
                        className="profile-overview__progress-fill"
                        style={{ width: `${Math.min(100, Math.round((baseRemaining / baseTotal) * 100))}%` }}
                      />
                    </div>
                  </div>
                  {extraTotal > 0 && (
                    <div className="profile-overview__budget-item">
                      <div className="profile-overview__budget-row">
                        <span>Дополнительный бюджет</span>
                        <strong>
                          {money(extraRemaining)} из {money(extraTotal)}
                        </strong>
                      </div>
                      <div className="profile-overview__progress-track" aria-hidden="true">
                        <div
                          className="profile-overview__progress-fill profile-overview__progress-fill--sky"
                          style={{ width: `${Math.min(100, Math.round((extraRemaining / extraTotal) * 100))}%` }}
                        />
                      </div>
                    </div>
                  )}
                </div>
              )}
            </section>

            {/* Предложение автопаузы / обмена остатка при отсутствии платных операций */}
            {(savings?.auto_pause_eligible || pause.isSuccess || exchange.isSuccess) && (
              <article className="cabinet-data__card profile-overview__autopause-card">
                <div className="profile-overview__autopause-head">
                  <Sparkles size={18} aria-hidden="true" />
                  <h3>Подписка без платных операций</h3>
                </div>
                {savings?.auto_pause_eligible && !pause.isSuccess && !exchange.isSuccess && (
                  <>
                    <p>
                      В этом периоде не было платных операций. Вы можете заморозить подписку по окончании оплаченного периода или обменять остаток бюджета на скидку для продления хранения (действует 30 дней).
                    </p>
                    <div className="cabinet-data__actions">
                      <button
                        type="button"
                        className="btn btn-outline sm"
                        disabled={pause.isPending || exchange.isPending}
                        onClick={() => pause.mutate()}
                      >
                        Подтвердить паузу в конце периода
                      </button>
                      <button
                        type="button"
                        className="btn btn-blue sm"
                        disabled={pause.isPending || exchange.isPending}
                        onClick={() => exchange.mutate()}
                      >
                        Обменять остаток на продление хранения
                      </button>
                    </div>
                  </>
                )}
                {pause.isSuccess && <p role="status">Пауза запланирована на конец текущего периода.</p>}
                {exchange.data && (
                  <p role="status">
                    Скидка {money(exchange.data.amount_minor)} действует до {formatDate(exchange.data.expires_at)} и применяется при заказе продлённого хранения.
                  </p>
                )}
                {(pause.isError || exchange.isError) && (
                  <p className="cabinet-data__error" role="alert">
                    Действие не выполнено. Обновите страницу и проверьте состояние подписки.
                  </p>
                )}
              </article>
            )}

            {/* Строка KPI-плиток */}
            <div className={`profile-overview__kpi-grid${isFamilyPlan ? ' profile-overview__kpi-grid--three' : ''}`}>
              {savings && (
                <article className="cabinet-data__card profile-overview__kpi-card profile-overview__kpi-card--green">
                  <div className="profile-overview__kpi-head">
                    <span className="profile-overview__kpi-icon profile-overview__kpi-icon--green">
                      <TrendingUp size={18} aria-hidden="true" />
                    </span>
                    <h3>Моя выгода</h3>
                  </div>
                  <p className="profile-overview__kpi-value profile-overview__kpi-value--green">
                    {money(savings.total_savings_minor)}
                  </p>
                  <p className="profile-overview__kpi-caption">
                    {sub ? 'Всего сэкономили за период' : 'Семейные скидки за текущие периоды'}{' '}
                    <strong>{money(savings.total_savings_minor)}</strong>
                  </p>
                  {sub?.period_start && sub.current_period_end && (
                    <p className="profile-overview__kpi-meta">
                      Период: {formatDate(sub.period_start)} – {formatDate(sub.current_period_end)}
                    </p>
                  )}
                  <ul className="profile-overview__savings-list">
                    {sub && (
                      <li>
                        <span>Скидки по личным бонусам</span>
                        <strong>{money(savings.saved_minor - savings.family_saved_minor)}</strong>
                      </li>
                    )}
                    {savings.family_saved_minor > 0 && (
                      <li>
                        <span>Семейные скидки за текущие периоды</span>
                        <strong>{money(savings.family_saved_minor)}</strong>
                      </li>
                    )}
                    {sub && (
                      <>
                        <li>
                          <span>Оплачено баллами</span>
                          <strong>{money(savings.spent_points_minor)}</strong>
                        </li>
                        <li>
                          <span>Стоимость тарифа для расчёта</span>
                          <strong>{money(savings.period_tariff_minor)}</strong>
                        </li>
                        <li>
                          <span>Выгода с учётом тарифа</span>
                          <strong>{money(savings.net_savings_minor)}</strong>
                        </li>
                      </>
                    )}
                    <li>
                      <span>Доступно баллов</span>
                      <strong>{money(savings.points_balance_minor)}</strong>
                    </li>
                  </ul>
                  {savings.points_next_expiry && (
                    <p className="profile-overview__kpi-meta">Ближайшее сгорание: {formatDate(savings.points_next_expiry)}</p>
                  )}
                  <div className="profile-overview__kpi-links">
                    <Link to="/profile/cashback">Посмотреть баллы</Link>
                    <Link to="/calculator">Рассчитать прогноз выгоды</Link>
                  </div>
                </article>
              )}

              {/* KPI 2: Выбранные категории / лимиты */}
              <article className="cabinet-data__card profile-overview__kpi-card">
                <div className="profile-overview__kpi-head">
                  <span className="profile-overview__kpi-icon profile-overview__kpi-icon--blue">
                    <Layers size={18} aria-hidden="true" />
                  </span>
                  <h3>Категории и лимиты</h3>
                </div>

                {sub?.tariff_version ? (
                  <>
                    <p className="profile-overview__kpi-caption">
                      Активно категорий: <strong>{currentCategories.length}</strong>
                      {categoriesSelection.data ? ` из ${categoriesSelection.data.limit}` : ''}
                    </p>
                    {currentCategories.length > 0 ? (
                      <div className="profile-overview__chips">
                        {currentCategories.map((code) => (
                          <span key={code} className="profile-overview__chip">
                            {categoryNameMap.get(code) ?? code}
                          </span>
                        ))}
                      </div>
                    ) : (
                      <p className="profile-overview__kpi-meta">Категории будут доступны после активации периода.</p>
                    )}
                    {nextCategories && nextCategories.length > 0 && (
                      <p className="profile-overview__kpi-meta">
                        На следующий период: {nextCategories.map((code) => categoryNameMap.get(code) ?? code).join(', ')}
                      </p>
                    )}
                  </>
                ) : (
                  <>
                    <p className="profile-overview__kpi-value">
                      {benefits.data?.items.filter((b) => b.active).length ?? 0}
                      <small> активных</small>
                    </p>
                    <p className="profile-overview__kpi-caption">
                      Доступно привилегий по тарифу: {benefits.data?.items.length ?? 0}
                    </p>
                  </>
                )}

                <div className="profile-overview__kpi-links">
                  <Link to={sub?.tariff_version ? '/profile/subscription' : '/profile/bonuses'}>
                    {sub?.tariff_version ? 'Настроить категории →' : 'Все бонусы →'}
                  </Link>
                </div>
              </article>

              {/* KPI 3: Семейный доступ (только для тарифа Семья / семейного участия) */}
              {isFamilyPlan && (
                <article className="cabinet-data__card profile-overview__kpi-card profile-overview__kpi-card--sand">
                  <div className="profile-overview__kpi-head">
                    <span className="profile-overview__kpi-icon profile-overview__kpi-icon--sand">
                      <Users size={18} aria-hidden="true" />
                    </span>
                    <h3>Семейный доступ</h3>
                  </div>
                  <p className="profile-overview__kpi-value">
                    {familyUsedSeats} из {familyTotalSeats} <small>мест</small>
                  </p>
                  <p className="profile-overview__kpi-caption">
                    {family.data?.owner_id === session.data?.id
                      ? 'Общий бюджет скидок для близких без списаний с их карт.'
                      : 'Вы подключены к семейной группе и пользуетесь общими льготами.'}
                  </p>
                  <div className="profile-overview__kpi-links">
                    <Link to="/profile/subscription?tab=family">Управлять →</Link>
                  </div>
                </article>
              )}
            </div>

            {/* Остатки бонусов (когда у пользователя есть бонусы по тарифу) */}
            {sub && benefits.data && benefits.data.items.length > 0 && (
              <article className="cabinet-data__card profile-overview__benefits-card">
                <div className="profile-overview__block-head">
                  <h3>Остатки бонусов</h3>
                  <Link to="/profile/bonuses">Перейти к бонусам</Link>
                </div>
                <div className="profile-overview__benefits-list">
                  {benefits.data.items.map((item) => (
                    <div className="profile-overview__benefit" key={item.id}>
                      <div className="profile-overview__benefit-top">
                        <h4>{item.name}</h4>
                        {item.remaining_cap_minor !== null && (
                          <span className="profile-overview__benefit-cap">
                            Лимит: {money(item.remaining_cap_minor)}
                          </span>
                        )}
                      </div>
                      {item.limit !== null && item.remaining !== null && (
                        <>
                          {item.limit > 0 && (
                            <progress max={item.limit} value={item.limit - item.remaining} aria-label={item.name} />
                          )}
                          <p>
                            Использовано {item.limit - item.remaining} из {item.limit}. Осталось {item.remaining}.
                          </p>
                        </>
                      )}
                      {item.reset_at && <p className="profile-overview__kpi-meta">Дата сброса: {formatDate(item.reset_at)}</p>}
                    </div>
                  ))}
                </div>
              </article>
            )}

            {/* Нижняя сетка: Отправления и быстрые действия + Последние операции */}
            <div className="profile-overview__bottom-grid">
              <article className="cabinet-data__card profile-overview__panel">
                <div className="profile-overview__block-head">
                  <h3>{recentOrders.length > 0 ? 'Отправления и заказы' : 'Быстрые действия с подпиской'}</h3>
                  <Link to="/profile/cashback">{recentOrders.length > 0 ? 'Кэшбэк →' : 'К бонусам →'}</Link>
                </div>

                {recentOrders.length > 0 ? (
                  <ul className="profile-overview__rows">
                    {recentOrders.map((order) => {
                      const serviceName =
                        cashback.data?.catalog.find((item) => item.code === order.service)?.name ?? order.service
                      return (
                        <li key={order.id} className="profile-overview__row">
                          <div className="profile-overview__row-main">
                            <span className="profile-overview__row-icon">
                              <Package size={16} aria-hidden="true" />
                            </span>
                            <div>
                              <strong>{serviceName}</strong>
                              <span>Заказ №{order.id}{order.refunded_at ? ' · Возвращён' : ''}</span>
                            </div>
                          </div>
                          <div className="profile-overview__row-value">
                            {order.earned_minor > 0 && (
                              <span className="is-positive">+{money(order.earned_minor)}</span>
                            )}
                            {order.spent_minor > 0 && (
                              <span className="is-muted">−{money(order.spent_minor)} б.</span>
                            )}
                          </div>
                        </li>
                      )
                    })}
                  </ul>
                ) : (
                  <div className="profile-overview__quick-grid">
                    {QUICK_ACTIONS.map((action) => {
                      const Icon = action.icon
                      return (
                        <Link key={action.title} to={action.to} className="profile-overview__quick-item">
                          <span className="profile-overview__quick-icon">
                            <Icon size={17} aria-hidden="true" />
                          </span>
                          <div>
                            <strong>{action.title}</strong>
                            <span>{action.subtitle}</span>
                          </div>
                        </Link>
                      )
                    })}
                  </div>
                )}
              </article>

              <article className="cabinet-data__card profile-overview__panel">
                <div className="profile-overview__block-head">
                  <h3>Последние операции</h3>
                  <Link to="/profile/history">Вся история →</Link>
                </div>

                {recentEvents.length > 0 ? (
                  <ul className="profile-overview__rows">
                    {recentEvents.map((event) => (
                      <li key={event.id} className="profile-overview__row">
                        <div className="profile-overview__row-main">
                          <span className="profile-overview__row-icon">
                            <CreditCard size={16} aria-hidden="true" />
                          </span>
                          <div>
                            <strong>{event.title}</strong>
                            <span>
                              {event.subtitle}
                              {event.date ? ` · ${formatDate(event.date)}` : ''}
                            </span>
                          </div>
                        </div>
                        <div className="profile-overview__row-value">
                          <span className={event.positive ? 'is-positive' : ''}>{event.amount}</span>
                        </div>
                      </li>
                    ))}
                  </ul>
                ) : (
                  <div className="profile-overview__empty-rows">
                    <p>Операций пока нет — после списаний или применения скидок они появятся здесь.</p>
                    <Link to="/profile/payments">Перейти к платежам →</Link>
                  </div>
                )}
              </article>
            </div>
          </div>
        )}
      </div>
    </CabinetSection>
  )
}
