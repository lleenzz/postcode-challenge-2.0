import { useEffect } from 'react'
import { Link, useParams } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import {
  ArrowLeft,
  ArrowRight,
  Building2,
  Calculator as CalculatorIcon,
  CheckCircle2,
  Info,
  Layers,
  ShieldCheck,
  Sparkles,
  Users,
  XCircle,
} from 'lucide-react'
import Header from '../../components/Header/Header'
import Logo from '../../components/Logo/Logo'
import { loadSession } from '../../api/auth'
import { loadPublicPlans } from '../../api/demand'
import { fetchCategories, fetchTariffs } from '../../api/economy'
import {
  formatBonusLimits,
  formatRubles,
  mergeTariffCatalog,
  resolveTariffSlug,
} from '../../data/tariffs'
import './TariffDetail.scss'

const FALLBACK_CATEGORIES = [
  { code: 'shipping_packaging', name: 'Отправления и упаковка', available_to_business: true },
  { code: 'pickup_storage', name: 'Получение и хранение', available_to_business: true },
  { code: 'courier_delivery', name: 'Курьер и доставка', available_to_business: true },
  { code: 'protection_returns', name: 'Защита и возвраты', available_to_business: true },
  { code: 'press_documents_goods', name: 'Пресса, документы и товары', available_to_business: true },
  { code: 'cashback', name: 'Почта.Бонус+', available_to_business: false },
]

export default function TariffDetail() {
  const { planSlug } = useParams<{ planSlug: string }>()
  const resolvedSlug = resolveTariffSlug(planSlug)

  const session = useQuery({
    queryKey: ['session'],
    queryFn: ({ signal }) => loadSession(signal),
    retry: false,
  })

  const catalog = useQuery({
    queryKey: ['demand-plans'],
    queryFn: ({ signal }) => loadPublicPlans(signal),
    retry: false,
  })

  const versionedTariffs = useQuery({
    queryKey: ['versioned-tariffs'],
    queryFn: ({ signal }) => fetchTariffs(signal),
    retry: false,
  })

  const categoriesQuery = useQuery({
    queryKey: ['tariff-categories'],
    queryFn: ({ signal }) => fetchCategories(signal),
    retry: false,
  })

  useEffect(() => {
    window.scrollTo({ top: 0, behavior: 'auto' })
  }, [resolvedSlug])

  const mergedTariffs = mergeTariffCatalog(versionedTariffs.data?.items, catalog.data?.items)
  const current = resolvedSlug ? mergedTariffs.find((t) => t.slug === resolvedSlug) : undefined

  const categories = categoriesQuery.data?.items ?? FALLBACK_CATEGORIES
  const availableCategories = current?.isBusiness
    ? categories.filter((c) => c.available_to_business)
    : categories

  const bonusMap = new Map(
    mergedTariffs.flatMap((t) => t.apiBonuses.map((b) => [b.code, b.name] as const))
  )

  if (!current) {
    return (
      <div className="tariff-detail-root">
        <Header />
        <main className="tariff-detail__not-found">
          <div className="tariff-detail__wrap">
            <div className="tariff-detail__not-found-card">
              <h1>Тариф не найден</h1>
              <p>Проверьте ссылку или выберите один из актуальных тарифов «Почта Премиум».</p>
              <div className="tariff-detail__not-found-actions">
                <Link to="/#plans-title" className="tariff-detail__btn tariff-detail__btn--primary">
                  <ArrowLeft size={16} />
                  <span>На главную к тарифам</span>
                </Link>
                <Link to="/plans/premium" className="tariff-detail__btn tariff-detail__btn--secondary">
                  Перейти к тарифу «Премиум»
                </Link>
              </div>
            </div>
          </div>
        </main>
      </div>
    )
  }

  const connectTo = session.data
    ? current.isBusiness
      ? `/business/subscription/versioned?plan=${current.slug}`
      : `/profile/subscription/versioned?plan=${current.slug}`
    : '/auth/login?return=subscription'

  return (
    <div className="tariff-detail-root">
      <Header />

      <main className="tariff-detail">
        {/* TOP NAVIGATION & OVERVIEW (#FFFFFF) */}
        <section className="tariff-detail__band tariff-detail__band--white tariff-detail__hero-section">
          <div className="tariff-detail__wrap">
            <div className="tariff-detail__topbar">
              <Link to="/#plans-title" className="tariff-detail__back-link">
                <ArrowLeft size={16} />
                <span>На главную к тарифам</span>
              </Link>

              <nav className="tariff-detail__switcher" aria-label="Быстрый выбор тарифа">
                {mergedTariffs.map((item) => (
                  <Link
                    key={item.slug}
                    to={`/plans/${item.slug}`}
                    className={`tariff-detail__switch-tab${item.slug === current.slug ? ' is-active' : ''}`}
                    aria-current={item.slug === current.slug ? 'page' : undefined}
                  >
                    <span>{item.name}</span>
                    <small>{formatRubles(item.priceKopecks)}</small>
                  </Link>
                ))}
              </nav>
            </div>

            <div className="tariff-detail__overview-card">
              <div className="tariff-detail__overview-main">
                <div className="tariff-detail__badges">
                  <span className="tariff-detail__audience-pill">
                    {current.isBusiness ? <Building2 size={14} /> : <Users size={14} />}
                    <span>{current.audienceLabel}</span>
                  </span>
                  {current.badge && (
                    <span className="tariff-detail__accent-pill">
                      <Sparkles size={13} />
                      <span>{current.badge}</span>
                    </span>
                  )}
                </div>

                <h1 className="tariff-detail__title">Тариф «{current.name}»</h1>
                <p className="tariff-detail__overview-text">{current.overview}</p>

                <div className="tariff-detail__key-specs">
                  <div className="tariff-detail__spec-chip">
                    <span className="tariff-detail__spec-label">Участники</span>
                    <strong>{current.seatsSummary}</strong>
                  </div>
                  <div className="tariff-detail__spec-chip">
                    <span className="tariff-detail__spec-label">Конструктор</span>
                    <strong>
                      {current.categoryLimit} из {current.totalCategories} категорий
                    </strong>
                  </div>
                  <div className="tariff-detail__spec-chip">
                    <span className="tariff-detail__spec-label">Бюджет выгоды</span>
                    <strong>
                      {formatRubles(current.baseBudgetKopecks)} + {formatRubles(current.extraBudgetKopecks)}
                    </strong>
                  </div>
                </div>
              </div>

              <aside className="tariff-detail__overview-aside">
                <div className="tariff-detail__price-block">
                  <span className="tariff-detail__price-amount">{formatRubles(current.priceKopecks)}</span>
                  <span className="tariff-detail__price-period">/ месяц</span>
                </div>
                <p className="tariff-detail__price-note">
                  Доступен пробный период 14 дней по предзаписи или мгновенное подключение в кабинете.
                </p>

                <div className="tariff-detail__cta-stack">
                  <Link to={connectTo} className="tariff-detail__btn tariff-detail__btn--primary">
                    <span>Подключить</span>
                    <ArrowRight size={16} />
                  </Link>
                  <Link to="/calculator" className="tariff-detail__btn tariff-detail__btn--secondary">
                    <CalculatorIcon size={16} />
                    <span>Рассчитать выгоду в калькуляторе</span>
                  </Link>
                  <Link to="/#preorder" className="tariff-detail__preorder-link">
                    Оставить предзапись на 14 дней
                  </Link>
                </div>
              </aside>
            </div>
          </div>
        </section>

        {/* DETAILED BREAKDOWN & HONEST FIT (#F6F7F9) */}
        <section
          className="tariff-detail__band tariff-detail__band--gray tariff-detail__details-section"
          aria-labelledby="details-title"
        >
          <div className="tariff-detail__wrap">
            <div className="tariff-detail__section-head">
              <h2 id="details-title">Подробные условия, бонусы и лимиты</h2>
              <p>
                Все параметры работы тарифа «{current.name}» — от расчётных бюджетов скидок до сервисных привилегий в отделениях.
              </p>
            </div>

            <div className="tariff-detail__breakdown-grid">
              {/* Card 1: Parameters & Budgets */}
              <article className="tariff-detail__panel">
                <div className="tariff-detail__panel-head">
                  <Layers size={20} className="tariff-detail__panel-icon" />
                  <h3>Бюджеты и лимиты конструктора</h3>
                </div>
                <dl className="tariff-detail__dl">
                  {current.detailedLimits.map((item) => (
                    <div key={item.title} className="tariff-detail__dl-row">
                      <dt>
                        <span>{item.title}</span>
                        {item.note && <small>{item.note}</small>}
                      </dt>
                      <dd>{item.value}</dd>
                    </div>
                  ))}
                </dl>
              </article>

              {/* Card 2: Bonuses & Categories */}
              <article className="tariff-detail__panel">
                <div className="tariff-detail__panel-head">
                  <ShieldCheck size={20} className="tariff-detail__panel-icon" />
                  <h3>Доступные категории и бонусы</h3>
                </div>

                <div className="tariff-detail__categories-box">
                  <span className="tariff-detail__sublabel">
                    Можно выбрать до {current.categoryLimit} из {availableCategories.length} категорий:
                  </span>
                  <div className="tariff-detail__category-tags">
                    {availableCategories.map((category) => (
                      <span key={category.code} className="tariff-detail__category-tag">
                        {category.name}
                      </span>
                    ))}
                  </div>
                </div>

                {current.apiBonuses.length > 0 ? (
                  <ul className="tariff-detail__bonuses-list">
                    {current.apiBonuses.map((bonus) => (
                      <li key={bonus.id} className="tariff-detail__bonus-item">
                        <div className="tariff-detail__bonus-top">
                          <span className="tariff-detail__bonus-name">{bonus.name}</span>
                          <span className="tariff-detail__bonus-val">{formatBonusLimits(bonus)}</span>
                        </div>
                        {bonus.exclusions && (
                          <p className="tariff-detail__bonus-excl">{bonus.exclusions}</p>
                        )}
                      </li>
                    ))}
                  </ul>
                ) : (
                  <ul className="tariff-detail__bonuses-list">
                    <li className="tariff-detail__bonus-item">
                      <div className="tariff-detail__bonus-top">
                        <span className="tariff-detail__bonus-name">Приоритетное обслуживание</span>
                        <span className="tariff-detail__bonus-val">{current.fastTrackSummary}</span>
                      </div>
                    </li>
                    <li className="tariff-detail__bonus-item">
                      <div className="tariff-detail__bonus-top">
                        <span className="tariff-detail__bonus-name">Курьерские привилегии</span>
                        <span className="tariff-detail__bonus-val">{current.courierSummary}</span>
                      </div>
                    </li>
                    <li className="tariff-detail__bonus-item">
                      <div className="tariff-detail__bonus-top">
                        <span className="tariff-detail__bonus-name">Пауза и управление</span>
                        <span className="tariff-detail__bonus-val">{current.pauseSummary}</span>
                      </div>
                    </li>
                  </ul>
                )}

                {current.isAssumption && (
                  <p className="tariff-detail__assumption-note">
                    <Info size={15} />
                    <span>
                      Параметры, ставки скидок и бюджеты являются расчётными допущениями демонстрационного прототипа.
                    </span>
                  </p>
                )}
              </article>
            </div>

            {/* Honest block: Worth it / Not worth it */}
            <div className="tariff-detail__fit-grid">
              <article className="tariff-detail__fit-card tariff-detail__fit-card--good">
                <h3>Кому тариф «{current.name}» выгоден</h3>
                <ul>
                  {current.worthItFor.map((point) => (
                    <li key={point}>
                      <CheckCircle2 size={18} className="tariff-detail__fit-icon-good" />
                      <span>{point}</span>
                    </li>
                  ))}
                </ul>
              </article>

              <article className="tariff-detail__fit-card tariff-detail__fit-card--avoid">
                <h3>Кому лучше выбрать другой вариант</h3>
                <ul>
                  {current.notWorthItFor.map((point) => (
                    <li key={point}>
                      <XCircle size={18} className="tariff-detail__fit-icon-avoid" />
                      <span>{point}</span>
                    </li>
                  ))}
                </ul>
              </article>
            </div>
          </div>
        </section>

        {/* FULL COMPARISON TABLE (#FFFFFF) */}
        <section
          className="tariff-detail__band tariff-detail__band--white tariff-detail__compare-section"
          aria-labelledby="compare-title"
        >
          <div className="tariff-detail__wrap">
            <div className="tariff-detail__section-head">
              <h2 id="compare-title">Сравнение всех тарифов</h2>
              <p>
                Сопоставьте условия тарифа «{current.name}» с остальной линейкой, чтобы выбрать оптимальный вариант.
              </p>
            </div>

            <div
              className="tariff-detail__table-wrapper"
              tabIndex={0}
              role="region"
              aria-label="Сводная таблица сравнения тарифов"
            >
              <table className="tariff-detail__table">
                <thead>
                  <tr>
                    <th scope="col">Параметр / Опция</th>
                    {mergedTariffs.map((item) => (
                      <th
                        key={item.slug}
                        scope="col"
                        className={item.slug === current.slug ? 'is-current-col' : undefined}
                      >
                        <Link to={`/plans/${item.slug}`} className="tariff-detail__table-col-link">
                          <span>{item.name}</span>
                          {item.slug === current.slug && (
                            <span className="tariff-detail__current-tag">Выбран</span>
                          )}
                        </Link>
                      </th>
                    ))}
                  </tr>
                </thead>
                <tbody>
                  <tr>
                    <th scope="row">Стоимость подписки</th>
                    {mergedTariffs.map((item) => (
                      <td
                        key={item.slug}
                        className={`tariff-detail__table-price${item.slug === current.slug ? ' is-current-col' : ''}`}
                      >
                        {formatRubles(item.priceKopecks)}
                        <small>/мес.</small>
                      </td>
                    ))}
                  </tr>
                  <tr>
                    <th scope="row">Участники и места</th>
                    {mergedTariffs.map((item) => (
                      <td
                        key={item.slug}
                        className={item.slug === current.slug ? 'is-current-col' : undefined}
                      >
                        {item.seatsSummary}
                      </td>
                    ))}
                  </tr>
                  <tr>
                    <th scope="row">Категории конструктора</th>
                    {mergedTariffs.map((item) => (
                      <td
                        key={item.slug}
                        className={item.slug === current.slug ? 'is-current-col' : undefined}
                      >
                        {item.categoryLimit} из {item.totalCategories}
                      </td>
                    ))}
                  </tr>
                  <tr>
                    <th scope="row">Базовый бюджет выгоды</th>
                    {mergedTariffs.map((item) => (
                      <td
                        key={item.slug}
                        className={item.slug === current.slug ? 'is-current-col' : undefined}
                      >
                        {formatRubles(item.baseBudgetKopecks)}/мес.
                      </td>
                    ))}
                  </tr>
                  <tr>
                    <th scope="row">Дополнительный бюджет</th>
                    {mergedTariffs.map((item) => (
                      <td
                        key={item.slug}
                        className={item.slug === current.slug ? 'is-current-col' : undefined}
                      >
                        до {formatRubles(item.extraBudgetKopecks)}/мес.
                      </td>
                    ))}
                  </tr>
                  <tr>
                    <th scope="row">Приоритетные визиты (Fast-Track)</th>
                    {mergedTariffs.map((item) => (
                      <td
                        key={item.slug}
                        className={item.slug === current.slug ? 'is-current-col' : undefined}
                      >
                        {item.fastTrackSummary}
                      </td>
                    ))}
                  </tr>
                  <tr>
                    <th scope="row">Курьерские условия</th>
                    {mergedTariffs.map((item) => (
                      <td
                        key={item.slug}
                        className={item.slug === current.slug ? 'is-current-col' : undefined}
                      >
                        {item.courierSummary}
                      </td>
                    ))}
                  </tr>
                  <tr>
                    <th scope="row">Пробный период (предзапись)</th>
                    {mergedTariffs.map((item) => (
                      <td
                        key={item.slug}
                        className={item.slug === current.slug ? 'is-current-col' : undefined}
                      >
                        {item.trialDays ? `${item.trialDays} дней` : '14 дней по предзаписи'}
                      </td>
                    ))}
                  </tr>
                  {Array.from(bonusMap, ([code, name]) => (
                    <tr key={code}>
                      <th scope="row">{name}</th>
                      {mergedTariffs.map((item) => {
                        const bonus = item.apiBonuses.find((b) => b.code === code)
                        return (
                          <td
                            key={item.slug}
                            className={item.slug === current.slug ? 'is-current-col' : undefined}
                          >
                            {bonus ? formatBonusLimits(bonus) : '—'}
                          </td>
                        )
                      })}
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        </section>
      </main>

      <footer className="tariff-detail__footer">
        <div className="tariff-detail__wrap tariff-detail__footer-inner">
          <div className="tariff-detail__footer-brand">
            <Link to="/" aria-label="Почта Премиум — на главную">
              <Logo />
            </Link>
            <span>Демонстрационный прототип «Почта Премиум» · Параметры тарифов являются расчётными допущениями.</span>
          </div>
          <div className="tariff-detail__footer-links">
            <Link to="/">На главную</Link>
            <Link to="/calculator">Калькулятор</Link>
            <Link to="/terms">Условия подписки</Link>
          </div>
        </div>
      </footer>
    </div>
  )
}
