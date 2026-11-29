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
  Users,
} from 'lucide-react'
import Header from '../../components/Header/Header'
import Logo from '../../components/Logo/Logo'
import PremiumParcel3D from '../../components/PremiumParcel3D/PremiumParcel3D'
import { loadPublicPlans, startVisit, track } from '../../api/demand'
import { fetchTariffs } from '../../api/economy'
import { formatRubles, mergeTariffCatalog, type MergedTariff } from '../../data/tariffs'
import PreorderForm from './PreorderForm'
import './Landing.scss'

function TariffCard({
  tariff,
  onSelect,
}: {
  tariff: MergedTariff
  onSelect: (preorderCode: string) => void
}) {
  return (
    <article className={`landing__plan-card${tariff.isRecommended ? ' is-recommended' : ''}`}>
      {tariff.badge && <div className="landing__plan-badge">{tariff.badge}</div>}

      <div className="landing__plan-header">
        <h3 className="landing__plan-title">{tariff.name}</h3>
        <p className="landing__plan-highlight">{tariff.tagline}</p>
      </div>

      <div className="landing__plan-pricing">
        <span className="landing__plan-amount">{formatRubles(tariff.priceKopecks)}</span>
        <span className="landing__plan-period">/ месяц</span>
      </div>

      <ul className="landing__plan-summary-list">
        {tariff.landingFeatures.map((feature) => (
          <li key={feature} className="landing__plan-summary-item">
            <CheckCircle2 size={16} className="landing__check-icon" />
            <span>{feature}</span>
          </li>
        ))}
      </ul>

      <div className="landing__plan-actions">
        <a
          className={`landing__button ${tariff.isRecommended ? 'landing__button--primary' : 'landing__button--secondary'}`}
          href="#preorder"
          onClick={() => onSelect(tariff.preorderCode)}
        >
          Выбрать {tariff.name}
        </a>
        <Link className="landing__plan-more-link" to={`/plans/${tariff.slug}`}>
          <span>Подробнее</span>
          <ArrowRight size={15} />
        </Link>
      </div>
    </article>
  )
}

function BusinessTariffCard({
  tariff,
  onSelect,
}: {
  tariff: MergedTariff
  onSelect: (preorderCode: string) => void
}) {
  return (
    <article className="landing__business-card">
      <div className="landing__business-main">
        <div className="landing__business-top">
          <span className="landing__business-badge">
            <Building2 size={14} />
            <span>{tariff.badge ?? 'B2B РЕШЕНИЕ'}</span>
          </span>
          <span className="landing__business-seats">
            <Users size={14} />
            <span>До {tariff.includedSeats} сотрудников + бесплатный бухгалтер</span>
          </span>
        </div>

        <h3 className="landing__business-title">{tariff.name}</h3>
        <p className="landing__business-tagline">{tariff.tagline}</p>

        <div className="landing__plan-pricing landing__business-pricing">
          <span className="landing__plan-amount">{formatRubles(tariff.priceKopecks)}</span>
          <span className="landing__plan-period">/ месяц</span>
        </div>

        <ul className="landing__plan-summary-list landing__business-list">
          {tariff.landingFeatures.map((feature) => (
            <li key={feature} className="landing__plan-summary-item">
              <CheckCircle2 size={16} className="landing__check-icon" />
              <span>{feature}</span>
            </li>
          ))}
        </ul>
      </div>

      <aside className="landing__business-aside">
        <div className="landing__business-highlight-box">
          <strong>Корпоративный контроль</strong>
          <p>
            Устанавливайте лимиты по сотрудникам, объединяйте отправки в партии без очереди и выгружайте закрывающие документы в одном кабинете.
          </p>
        </div>

        <div className="landing__business-actions">
          <a
            className="landing__button landing__button--primary"
            href="#preorder"
            onClick={() => onSelect(tariff.preorderCode)}
          >
            Выбрать {tariff.name}
          </a>
          <Link className="landing__button landing__button--secondary" to={`/plans/${tariff.slug}`}>
            <span>Подробнее</span>
            <ArrowRight size={15} />
          </Link>
          <Link className="landing__business-cabinet-link" to="/business">
            <span>Перейти в раздел для бизнеса</span>
            <ArrowRight size={15} />
          </Link>
        </div>
      </aside>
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

const steps = [
  {
    num: '01',
    title: 'Рассчитайте выгоду',
    text: 'Укажите количество посылок и нужные услуги в калькуляторе — сервис сразу покажет чистую экономию.',
  },
  {
    num: '02',
    title: 'Выберите тариф и категории',
    text: 'Подключите «Старт», «Премиум», «Семью» или «Бизнес» и отметьте только те категории, которыми пользуетесь.',
  },
  {
    num: '03',
    title: 'Попробуйте 14 дней',
    text: 'Оставьте предзапись без привязки карты или активируйте тестовую оплату в личном кабинете.',
  },
  {
    num: '04',
    title: 'Управляйте в 1 клик',
    text: 'Отслеживайте бюджет выгоды, ставьте подписку на автопаузу или отменяйте продление без скрытых шагов.',
  },
]

const faqItems = [
  {
    q: 'Сколько стоит подписка и как происходит списание?',
    a: 'Для частных лиц доступны тарифы «Старт» за 29 ₽/мес, «Премиум» за 99 ₽/мес и «Семья» до 5 человек за 169 ₽/мес. Для компаний действует тариф «Бизнес» за 1 250 ₽/мес (до 5 сотрудников и бесплатный доступ для бухгалтера). В рамках демонстрационного прототипа списания имитируются.',
  },
  {
    q: 'Будут ли списания после заполнения предзаписи?',
    a: 'Нет. Форма предзаписи лишь фиксирует интерес к выбранному тарифу и условия 14-дневного пробного периода. Данные карты не запрашиваются, а оформление происходит только после входа в личный кабинет.',
  },
  {
    q: 'Как поставить подписку на паузу или отменить её?',
    a: 'В личном кабинете в разделе «Подписка» вы можете в один клик поставить подписку на паузу (или настроить автопаузу) и отключить продление. Уже оплаченные привилегии сохраняются до конца текущего расчётного периода.',
  },
  {
    q: 'Чем отличаются бюджет выгоды и приоритетные визиты?',
    a: 'В каждый тариф заложен фиксированный базовый и дополнительный бюджет в рублях на скидки (от 15 + 45 ₽ на «Старте» до 740 + 1 760 ₽ в «Бизнесе»), а также квота визитов Fast-Track без ожидания в общей очереди.',
  },
]

export default function Landing() {
  const { search, hash } = useLocation()
  const [plan, setPlan] = useState('')
  const [audience, setAudience] = useState<'individual' | 'business'>('individual')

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

  const versionedTariffs = useQuery({
    queryKey: ['versioned-tariffs'],
    queryFn: ({ signal }) => fetchTariffs(signal),
    retry: false,
  })

  useEffect(() => {
    if (hash === '#plans-title') {
      document.getElementById('plans-title')?.scrollIntoView({ behavior: 'smooth' })
    } else if (hash === '#preorder') {
      document.getElementById('preorder')?.scrollIntoView({ behavior: 'smooth' })
    }
  }, [hash])

  const plans = catalog.data?.items ?? []
  const tariffs = versionedTariffs.data?.items
  const mergedTariffs = mergeTariffCatalog(tariffs, plans)
  const b2cTariffs = mergedTariffs.filter((item) => !item.isBusiness)
  const businessTariff = mergedTariffs.find((item) => item.isBusiness)

  const validCodes = new Set(plans.map((p) => p.code))

  const emit = (event: 'plan_select' | 'cta_click', code?: string) => {
    const safeEventCode = code && validCodes.has(code) ? code : ''
    if (visit.data) track(event, safeEventCode)
    else if (visit.isPending) {
      void visit
        .refetch({ cancelRefetch: false })
        .then((result) => {
          if (result.data) track(event, safeEventCode)
        })
        .catch(() => undefined)
    }
  }

  const select = (code: string) => {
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
        {/* SECTION 1 (WHITE): PREMIUM HERO + QUICK ACCESS BAR */}
        <div className="landing__band landing__band--white">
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
                      ? 'Приоритет в очереди без ожидания, скидка 5% на отправления и скидка на платное хранение от 29 ₽/мес.'
                      : 'Единый счёт раз в месяц, партионный приём без очередей, персональные лимиты сотрудников и API.'}
                  </p>

                  <div className="landing__hero-actions">
                    <Link
                      className="landing__button landing__button--hero-primary"
                      to="/calculator"
                      onClick={() => emit('cta_click')}
                    >
                      <span>Рассчитать выгоду</span>
                      <ArrowRight size={16} />
                    </Link>
                    <a
                      className="landing__button landing__button--hero-ghost"
                      href="#plans-title"
                      onClick={() => emit('cta_click')}
                    >
                      Тарифы и условия
                    </a>
                  </div>
                </div>

                <div className="landing__hero-card-col">
                  <PremiumParcel3D />
                </div>
              </div>
            </div>
          </section>

          {/* QUICK ACCESS BAR — non-interactive informational showcase */}
          <div className="landing__wrap landing__quick-wrap">
            <section className="landing__quick-bar" aria-label="Ключевые преимущества">
              <div className="landing__quick-grid">
                {quickFeatures.map((item) => {
                  const Icon = item.icon
                  return (
                    <div key={item.id} className="landing__quick-item">
                      <div className="landing__quick-icon-wrap">
                        <Icon size={22} />
                      </div>
                      <span className="landing__quick-title">{item.title}</span>
                      <span className="landing__quick-hint">{item.short}</span>
                    </div>
                  )
                })}
              </div>
            </section>
          </div>
        </div>

        {/* SECTION 2 (LIGHT GRAY #F6F7F9): TARIFFS */}
        <section className="landing__band landing__band--gray landing__plans-section" aria-labelledby="plans-title">
          <div className="landing__wrap">
            <div className="landing__section-header">
              <h2 id="plans-title">
                {audience === 'individual' ? 'Тарифы для частных лиц' : 'Решение для бизнеса'}
              </h2>
              <p className="landing__section-desc">
                {audience === 'individual'
                  ? 'Выберите подходящий уровень выгоды и нужные категории скидок. Условия прозрачны до оплаты.'
                  : 'Корпоративная подписка с общим бюджетом, лимитами сотрудников и закрывающими документами.'}
              </p>

              <div className="landing__audience-switch" role="tablist" aria-label="Переключение аудитории тарифов">
                <button
                  type="button"
                  role="tab"
                  aria-selected={audience === 'individual'}
                  className={`landing__audience-btn${audience === 'individual' ? ' is-active' : ''}`}
                  onClick={() => setAudience('individual')}
                >
                  Частным лицам
                </button>
                <button
                  type="button"
                  role="tab"
                  aria-selected={audience === 'business'}
                  className={`landing__audience-btn${audience === 'business' ? ' is-active' : ''}`}
                  onClick={() => setAudience('business')}
                >
                  Для бизнеса
                </button>
              </div>
            </div>

            {(catalog.isError || versionedTariffs.isError) && !mergedTariffs.length && (
              <p className="landing__error" role="alert">
                Не удалось загрузить тарифы.{' '}
                <button
                  type="button"
                  onClick={() => {
                    void catalog.refetch()
                    void versionedTariffs.refetch()
                  }}
                >
                  Повторить попытку
                </button>
              </p>
            )}

            {audience === 'individual' ? (
              <div className="landing__plans-grid landing__plans-grid--three">
                {b2cTariffs.map((tariff) => (
                  <TariffCard key={tariff.slug} tariff={tariff} onSelect={choose} />
                ))}
              </div>
            ) : (
              businessTariff && <BusinessTariffCard tariff={businessTariff} onSelect={choose} />
            )}
          </div>
        </section>

        {/* SECTION 3 (WHITE #FFFFFF): HOW IT WORKS */}
        <section className="landing__band landing__band--white landing__steps-section" aria-labelledby="steps-title">
          <div className="landing__wrap">
            <div className="landing__section-header">
              <h2 id="steps-title">Как подключить и пользоваться</h2>
              <p className="landing__section-desc">
                Четыре понятных шага от расчёта выгоды до управления подпиской в личном кабинете
              </p>
            </div>

            <div className="landing__steps-grid">
              {steps.map((step) => (
                <article key={step.num} className="landing__step-card">
                  <span className="landing__step-num">{step.num}</span>
                  <h3>{step.title}</h3>
                  <p>{step.text}</p>
                </article>
              ))}
            </div>

            <div className="landing__steps-cta">
              <Link
                to="/auth/login?return=subscription"
                className="landing__button landing__button--primary"
                onClick={() => emit('cta_click')}
              >
                <span>Подключить в личном кабинете</span>
                <ArrowRight size={16} />
              </Link>
            </div>
          </div>
        </section>

        {/* SECTION 4 (LIGHT GRAY #F6F7F9): FAQ */}
        <section className="landing__band landing__band--gray landing__faq-section" aria-labelledby="faq-title">
          <div className="landing__wrap">
            <div className="landing__section-header">
              <h2 id="faq-title">Частые вопросы</h2>
              <p className="landing__section-desc">Всё о тарифах, оплате, паузе и условиях отмены</p>
            </div>

            <div className="landing__faq-list">
              {faqItems.map((item) => (
                <details key={item.q} className="landing__faq-item">
                  <summary className="landing__faq-summary">
                    <span>{item.q}</span>
                    <ChevronDown size={18} className="landing__faq-arrow" />
                  </summary>
                  <div className="landing__faq-content">
                    <p>{item.a}</p>
                  </div>
                </details>
              ))}
            </div>
          </div>
        </section>

        {/* SECTION 5 (WHITE #FFFFFF): PREORDER FORM */}
        <section className="landing__band landing__band--white landing__preorder-section">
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
              tariffs={tariffs}
              plan={plan}
              onPlan={select}
              version={visit.data?.consent_version}
            />
          </div>
        </section>
      </main>

      {/* SECTION 6 (LIGHT GRAY #F6F7F9): FOOTER */}
      <footer className="landing__footer">
        <div className="landing__wrap landing__footer-container">
          <div className="landing__footer-top">
            <div className="landing__footer-brand">
              <Link to="/" className="landing__footer-logo" aria-label="Почта Премиум — на главную">
                <Logo />
              </Link>
              <p className="landing__footer-subtitle">
                Подписка Почты России на выгодную отправку, получение и корпоративную логистику.
              </p>
            </div>

            <nav className="landing__footer-nav" aria-label="Навигация в подвале">
              <div className="landing__footer-col">
                <span className="landing__footer-col-title">Сервис</span>
                <a href="#plans-title">Тарифы</a>
                <Link to="/calculator">Калькулятор выгоды</Link>
                <Link to="/business">Для бизнеса</Link>
                <Link to="/auth/login">Личный кабинет</Link>
              </div>
              <div className="landing__footer-col">
                <span className="landing__footer-col-title">Документы</span>
                <Link to="/terms">Условия подписки</Link>
                <Link to="/terms#cancellation">Порядок отказа и отмены</Link>
                <Link to="/terms#privacy">Обработка персональных данных</Link>
              </div>
            </nav>
          </div>

          <div className="landing__footer-bottom">
            <p>
              Демонстрационный и учебный прототип «Почта Премиум». Тарифы, лимиты и партнёрские условия являются расчётными допущениями; реальные платежи и банковские карты не используются.
            </p>
          </div>
        </div>
      </footer>
    </div>
  )
}
