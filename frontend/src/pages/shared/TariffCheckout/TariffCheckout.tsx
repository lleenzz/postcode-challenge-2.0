import { useRef, useState, type FormEvent } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link, useSearchParams } from 'react-router-dom'
import { ArrowLeft, Calculator, Check, CheckCircle2, CreditCard, ShieldCheck, Users } from 'lucide-react'
import { loadSession } from '../../../api/auth'
import { loadSubscription } from '../../../api/subscription'
import {
  checkoutConsentVersion,
  checkoutTariff,
  fetchCategories,
  fetchCompanies,
  fetchCompanyTariff,
  fetchTariffs,
  money,
  quoteSeats,
  type CheckoutInput,
  type Tariff,
} from '../../../api/economy'
import {
  formatCategoryLimitHeading,
  formatRubles,
  getCategoryDetails,
  resolveTariffSlug,
  TARIFF_CATALOG,
} from '../../../data/tariffs'
import '../../../components/Button/Button.scss'
import './TariffCheckout.scss'

export default function TariffCheckout({ business = false }: { business?: boolean }) {
  const [params] = useSearchParams()
  const tariffs = useQuery({ queryKey: ['versioned-tariffs'], queryFn: ({ signal }) => fetchTariffs(signal) })
  const available = tariffs.data?.items.filter((item) => (item.audience === 'b2b') === business) ?? []
  const [selected, setSelected] = useState(params.get('plan') ?? '')
  const plan = available.find((item) => item.code === selected) ?? available[0]

  return (
    <section className={`tariff-checkout${business ? ' cabinet-workspace' : ' cabinet-section'}`}>
      <div className="tariff-checkout__header">
        <div>
          <Link to={business ? '/business/subscription' : '/profile/subscription'} className="tariff-checkout__back">
            <ArrowLeft size={16} aria-hidden="true" />
            <span>Вернуться к подписке</span>
          </Link>
          <h1>Подключение тарифа</h1>
          <p className="tariff-checkout__desc">
            {business
              ? 'Настройте число мест, категории выгоды и подтвердите условия подключения для компании.'
              : 'Выберите тариф Почта Премиум и категории выгоды на следующие 30 дней.'}
          </p>
        </div>
        <Link to={business ? '/calculator/versioned?mode=b2b' : '/calculator'} className="btn btn-outline sm">
          <Calculator size={16} aria-hidden="true" />
          <span>Рассчитать выгоду</span>
        </Link>
      </div>

      {tariffs.isPending && (
        <div className="tariff-checkout__card" role="status">
          Загружаем тарифы…
        </div>
      )}
      {tariffs.isError && (
        <div className="cabinet-data__error" role="alert">
          Не удалось загрузить тарифы.
        </div>
      )}
      {tariffs.isSuccess && !plan && <div className="tariff-checkout__card">Нет доступных тарифов.</div>}

      {plan && (
        <div className="tariff-checkout__stack">
          {!business && available.length > 0 ? (
            <div className="tariff-checkout__plan-cards" role="radiogroup" aria-label="Доступные тарифы">
              {available.map((item) => {
                const slug = resolveTariffSlug(item.code)
                const meta = slug ? TARIFF_CATALOG[slug] : undefined
                const isSelected = item.code === plan.code

                return (
                  <button
                    key={item.code}
                    type="button"
                    role="radio"
                    aria-checked={isSelected}
                    className={`tariff-checkout__plan-card${isSelected ? ' is-selected' : ''}`}
                    onClick={() => setSelected(item.code)}
                  >
                    <div className="tariff-checkout__plan-card-top">
                      <strong>{item.name}</strong>
                      {meta?.badge && <span className="tariff-checkout__plan-badge">{meta.badge}</span>}
                    </div>
                    <div className="tariff-checkout__plan-price">
                      <span>{formatRubles(item.price_kopecks)}</span>
                      <small>/ 30 дней</small>
                    </div>
                    <p className="tariff-checkout__plan-meta">
                      {item.category_limit} из 6 категорий · {item.included_seats}{' '}
                      {item.included_seats === 1 ? 'место' : 'мест'}
                    </p>
                  </button>
                )
              })}
            </div>
          ) : (
            <div className="tariff-checkout__card tariff-checkout__select-card">
              <label className="tariff-checkout__field">
                <span>Тариф</span>
                <select value={plan.code} onChange={(event) => setSelected(event.target.value)}>
                  {available.map((item) => (
                    <option key={item.code} value={item.code}>
                      {item.name} · {money(item.price_kopecks)}
                    </option>
                  ))}
                </select>
              </label>
            </div>
          )}

          <CheckoutForm
            key={`${plan.code}:${plan.version}`}
            plan={plan}
            business={business}
            initialSeats={plan.code === params.get('plan') ? Number(params.get('seats')) : 0}
            initialCategories={plan.code === params.get('plan') ? params.getAll('category') : []}
          />
        </div>
      )}
    </section>
  )
}

function CheckoutForm({
  plan,
  business,
  initialSeats,
  initialCategories,
}: {
  plan: Tariff
  business: boolean
  initialSeats: number
  initialCategories: string[]
}) {
  const client = useQueryClient()
  const { data: session } = useQuery({ queryKey: ['session'], queryFn: ({ signal }) => loadSession(signal), retry: false })
  const [seats, setSeats] = useState(initialSeats > 0 && initialSeats <= 10000 ? initialSeats : plan.included_seats)
  const [selected, setSelected] = useState(initialCategories)
  const [confirmedPrice, setConfirmedPrice] = useState<number | null>(null)
  const [personalDataConsent, setPersonalDataConsent] = useState(false)
  const [company, setCompany] = useState('')
  const [after, setAfter] = useState(0)
  const retry = useRef<{ payload: string; key: string } | null>(null)

  const categories = useQuery({ queryKey: ['tariff-categories'], queryFn: ({ signal }) => fetchCategories(signal) })
  const currentPersonal = useQuery({
    queryKey: ['subscription'],
    queryFn: ({ signal }) => loadSubscription(signal),
    enabled: !business && Boolean(session),
    retry: false,
  })
  const companies = useQuery({
    queryKey: ['tariff-checkout-companies', session?.id, after],
    queryFn: ({ signal }) => fetchCompanies(after, signal),
    enabled: business && Boolean(session),
  })
  const currentCompany = useQuery({
    queryKey: ['versioned-company-subscription', session?.id, company],
    queryFn: ({ signal }) => fetchCompanyTariff(Number(company), signal),
    enabled: business && Boolean(session && company),
  })

  const personalSub = !business ? currentPersonal.data : null
  const personalPeriodEnd = personalSub?.access_until ?? personalSub?.current_period_end ?? null
  const personalPeriodActive = !personalPeriodEnd || Date.parse(personalPeriodEnd) > Date.now()
  const isBlockingPersonalSub = Boolean(
    personalSub &&
      (personalSub.status === 'active' ||
        personalSub.status === 'paused' ||
        personalSub.status === 'trial' ||
        personalSub.status === 'pending' ||
        (personalSub.status === 'cancelled' && personalPeriodActive)),
  )
  const personalPlanSlug = resolveTariffSlug(personalSub?.plan_code)
  const personalPlanName =
    (personalPlanSlug && TARIFF_CATALOG[personalPlanSlug]?.name) || personalSub?.tariff_name || 'текущая подписка'
  const personalEndFormatted = personalPeriodEnd ? new Date(personalPeriodEnd).toLocaleDateString('ru-RU') : null

  const admins = companies.data?.filter((item) => item.role === 'company_admin') ?? []
  const requiredSeats = admins.find((item) => String(item.id) === company)?.required_seats ?? 1
  const next = companies.data?.[19]?.id
  const seatsValid = Number.isInteger(seats) && seats >= requiredSeats && seats <= 10000
  const quote = useQuery({
    queryKey: ['tariff-seat-quote', plan.code, plan.version, seats],
    queryFn: ({ signal }) => quoteSeats(plan.code, seats, signal),
    enabled: seatsValid,
  })
  const accepted = quote.data?.price_kopecks === confirmedPrice
  const allowed = categories.data?.items.filter((category) => !business || category.available_to_business) ?? []
  const choices = [...new Set(selected)].filter((code) => allowed.some((item) => item.code === code))

  const mutation = useMutation({
    mutationFn: (input: CheckoutInput) => {
      const payload = JSON.stringify(input)
      if (retry.current?.payload !== payload) retry.current = { payload, key: globalThis.crypto.randomUUID() }
      return checkoutTariff(input, retry.current.key)
    },
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: ['subscription'] })
      void client.invalidateQueries({ queryKey: ['versioned-company-subscription', session?.id, company] })
    },
  })

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (
      !personalDataConsent ||
      !accepted ||
      !quote.data ||
      !choices.length ||
      choices.length > plan.category_limit ||
      (!business && (isBlockingPersonalSub || (Boolean(session) && currentPersonal.isPending))) ||
      (business && (!company || !currentCompany.isSuccess || Boolean(currentCompany.data)))
    ) {
      return
    }
    mutation.mutate({
      plan_code: plan.code,
      tariff_version: plan.version,
      seats,
      categories: choices,
      company_id: business ? Number(company) : undefined,
      confirmed_price_minor: quote.data.price_kopecks,
      personal_data_consent: personalDataConsent,
      consent_version: checkoutConsentVersion,
    })
  }

  if (mutation.data) {
    return (
      <div className="tariff-checkout__card tariff-checkout__success" role="status">
        <span className="tariff-checkout__success-icon">
          <CheckCircle2 size={24} aria-hidden="true" />
        </span>
        <h2>{mutation.data.status === 'active' ? 'Тариф подключён.' : 'Платёж в обработке.'}</h2>
        {mutation.data.current_period_end && (
          <p>Доступ до {new Date(mutation.data.current_period_end).toLocaleDateString('ru-RU')}.</p>
        )}
        <Link to={business ? '/business/subscription' : '/profile/subscription'} className="btn btn-blue sm">
          Вернуться к подписке
        </Link>
      </div>
    )
  }

  return (
    <form className="tariff-checkout__form" onSubmit={submit}>
      {!business && isBlockingPersonalSub && personalSub && (
        <div className="tariff-checkout__notice" role="status">
          <p>
            {personalSub.status === 'pending'
              ? 'Предыдущий платёж по подписке ещё обрабатывается. Дождитесь обновления статуса в разделе «Подписка».'
              : personalSub.status === 'paused'
                ? `У вас уже есть подписка «${personalPlanName}» на заморозке. Управлять текущим тарифом можно в разделе «Подписка».`
                : `Текущая подписка «${personalPlanName}» действует${personalEndFormatted ? ` до ${personalEndFormatted}` : ''}. Новый тариф можно оформить после окончания оплаченного периода.`}
          </p>
          <Link to="/profile/subscription" className="tariff-checkout__terms-link">
            Перейти к управлению подпиской
          </Link>
        </div>
      )}
      {business && (
        <div className="tariff-checkout__card tariff-checkout__block">
          {companies.isPending && <p role="status">Загружаем компании…</p>}
          {companies.isError && (
            <p className="cabinet-data__error" role="alert">
              Не удалось загрузить компании.
            </p>
          )}
          {companies.isSuccess && admins.length === 0 && (
            <p>На этой странице нет компаний, в которых вы администратор.</p>
          )}
          <label className="tariff-checkout__field">
            <span>Компания</span>
            <select
              required
              value={company}
              disabled={mutation.isPending}
              onChange={(event) => {
                const id = event.target.value
                const minimum = admins.find((item) => String(item.id) === id)?.required_seats ?? 1
                setCompany(id)
                setSeats((previous) => Math.max(minimum, Number.isFinite(previous) ? previous : plan.included_seats))
                setConfirmedPrice(null)
              }}
            >
              <option value="">Выберите компанию</option>
              {admins.map((item) => (
                <option key={item.id} value={item.id}>
                  {item.name}
                </option>
              ))}
            </select>
          </label>
          {company && currentCompany.isPending && <p role="status">Проверяем подписку компании…</p>}
          {currentCompany.isError && (
            <p className="cabinet-data__error" role="alert">
              Не удалось проверить действующую подписку компании.
            </p>
          )}
          {currentCompany.data && (
            <p className="tariff-checkout__notice">
              Действует тариф {currentCompany.data.tariff_name} на {currentCompany.data.seats} мест до{' '}
              {new Date(currentCompany.data.current_period_end).toLocaleDateString('ru-RU')}.
            </p>
          )}
          <div className="tariff-checkout__pager">
            {after > 0 && (
              <button
                type="button"
                className="btn btn-outline sm"
                onClick={() => {
                  setAfter(0)
                  setCompany('')
                  setConfirmedPrice(null)
                }}
              >
                Первая страница
              </button>
            )}
            {next && (
              <button
                type="button"
                className="btn btn-outline sm"
                onClick={() => {
                  setAfter(next)
                  setCompany('')
                  setConfirmedPrice(null)
                }}
              >
                Следующая страница
              </button>
            )}
          </div>
        </div>
      )}

      {plan.extra_seat_price_kopecks !== null && (
        <div className="tariff-checkout__card tariff-checkout__block">
          <div className="tariff-checkout__block-head">
            <span className="tariff-checkout__icon">
              <Users size={18} aria-hidden="true" />
            </span>
            <div>
              <h3>Количество участников</h3>
              <p>
                В тариф включено {plan.included_seats} мест. Допместо — {money(plan.extra_seat_price_kopecks)} за 30 дней.
              </p>
            </div>
          </div>
          <label className="tariff-checkout__field">
            <span>Число мест</span>
            <input
              type="number"
              min={requiredSeats}
              max="10000"
              required
              value={Number.isFinite(seats) ? seats : ''}
              disabled={mutation.isPending}
              onChange={(event) => {
                setSeats(event.target.valueAsNumber)
                setConfirmedPrice(null)
              }}
            />
          </label>
          {business && company && (
            <p className="tariff-checkout__hint">
              По составу компании требуется {requiredSeats} мест. Бухгалтеры в расчёт не входят.
            </p>
          )}
        </div>
      )}

      <fieldset className="tariff-checkout__card tariff-checkout__block" disabled={mutation.isPending}>
        <div className="tariff-checkout__block-head">
          <div>
            <legend className="tariff-checkout__legend">{formatCategoryLimitHeading(plan.category_limit)}</legend>
            <p className="tariff-checkout__hint">Отметьте приоритетные категории скидок на следующие 30 дней.</p>
          </div>
          <span className="tariff-checkout__counter">
            {choices.length} из {plan.category_limit}
          </span>
        </div>

        {categories.isPending && <p role="status">Загружаем категории…</p>}
        {categories.isError && (
          <p className="cabinet-data__error" role="alert">
            Не удалось загрузить категории.
          </p>
        )}
        {categories.isSuccess && allowed.length === 0 && <p>Нет доступных категорий.</p>}

        <div className="tariff-checkout__cat-grid">
          {allowed.map((item) => {
            const isChecked = choices.includes(item.code)
            const isDisabled = !isChecked && choices.length >= plan.category_limit
            const details = getCategoryDetails(item.code, business)

            return (
              <label
                key={item.code}
                className={`tariff-checkout__cat-card${isChecked ? ' is-selected' : ''}${isDisabled ? ' is-disabled' : ''}`}
              >
                <input
                  type="checkbox"
                  className="tariff-checkout__cat-input"
                  checked={isChecked}
                  disabled={isDisabled}
                  onChange={(event) => {
                    setSelected(
                      event.target.checked ? [...choices, item.code] : choices.filter((code) => code !== item.code),
                    )
                    setConfirmedPrice(null)
                  }}
                />
                <span className="tariff-checkout__cat-check" aria-hidden="true">
                  {isChecked && <Check size={14} />}
                </span>
                <span className="tariff-checkout__cat-body">
                  <span className="tariff-checkout__cat-top">
                    <strong className="tariff-checkout__cat-name">{item.name}</strong>
                    {details.badge && <span className="tariff-checkout__cat-badge">{details.badge}</span>}
                  </span>
                  <small className="tariff-checkout__cat-desc">{details.description}</small>
                </span>
              </label>
            )
          })}
        </div>
      </fieldset>

      {quote.isFetching && seatsValid && (
        <div className="tariff-checkout__card" role="status">
          Рассчитываем стоимость…
        </div>
      )}
      {quote.isError && (
        <div className="cabinet-data__error" role="alert">
          Цена для этого числа мест недоступна.
        </div>
      )}

      {quote.data && (
        <div className="tariff-checkout__card tariff-checkout__summary">
          <div className="tariff-checkout__summary-head">
            <span className="tariff-checkout__icon">
              <CreditCard size={18} aria-hidden="true" />
            </span>
            <div>
              <h3>Итоговые условия</h3>
              <p className="tariff-checkout__total">К оплате {money(quote.data.price_kopecks)} за 30 дней.</p>
            </div>
          </div>

          <div className="tariff-checkout__budgets">
            <div>
              <span>Базовый бюджет</span>
              <strong>{money(quote.data.base_budget_kopecks)}</strong>
            </div>
            <div>
              <span>Дополнительный бюджет</span>
              <strong>{money(quote.data.extra_budget_kopecks)}</strong>
            </div>
          </div>

          <p className="tariff-checkout__hint">
            {business
              ? 'Разовая оплата на 30 дней без автоматического продления.'
              : 'Подписка продлевается каждые 30 дней. Автопродление можно отключить в кабинете, доступ сохранится до конца оплаченного периода.'}
          </p>

          <div className="tariff-checkout__consents">
            <label className="tariff-checkout__consent-row">
              <input
                type="checkbox"
                required
                checked={accepted}
                disabled={mutation.isPending}
                onChange={(event) => setConfirmedPrice(event.target.checked ? quote.data.price_kopecks : null)}
              />
              <span>Подтверждаю цену, выбранные категории и условия подписки</span>
            </label>

            <label className="tariff-checkout__consent-row">
              <input
                type="checkbox"
                required
                checked={personalDataConsent}
                disabled={mutation.isPending}
                onChange={(event) => setPersonalDataConsent(event.target.checked)}
              />
              <span>Соглашаюсь на обработку персональных данных для оформления и обслуживания подписки</span>
            </label>

            <Link to="/terms#checkout-privacy" className="tariff-checkout__terms-link">
              <ShieldCheck size={15} aria-hidden="true" />
              <span>Условия обработки персональных данных при подключении тарифа</span>
            </Link>
          </div>
        </div>
      )}

      {mutation.isError && (
        <p className="cabinet-data__error" role="alert">
          {mutation.error.message}
        </p>
      )}

      <div className="tariff-checkout__submit">
        <button
          type="submit"
          className="btn btn-blue"
          disabled={
            !personalDataConsent ||
            !accepted ||
            !quote.data ||
            quote.isFetching ||
            !choices.length ||
            choices.length > plan.category_limit ||
            (!business && (isBlockingPersonalSub || (Boolean(session) && currentPersonal.isPending))) ||
            (business && (!company || !currentCompany.isSuccess || Boolean(currentCompany.data))) ||
            mutation.isPending
          }
        >
          {mutation.isPending ? 'Подключаем…' : 'Оформить подписку'}
        </button>
      </div>
    </form>
  )
}
