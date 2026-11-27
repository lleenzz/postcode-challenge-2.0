import { useRef, useState, type FormEvent } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link, useSearchParams } from 'react-router-dom'
import { loadSession } from '../../../api/auth'
import { checkoutConsentVersion, checkoutTariff, fetchCategories, fetchCompanies, fetchCompanyTariff, fetchTariffs, money, quoteSeats, type CheckoutInput, type Tariff } from '../../../api/economy'

export default function TariffCheckout({ business = false }: { business?: boolean }) {
  const [params] = useSearchParams()
  const tariffs = useQuery({ queryKey: ['versioned-tariffs'], queryFn: ({ signal }) => fetchTariffs(signal) })
  const available = tariffs.data?.items.filter(item => (item.audience === 'b2b') === business) ?? []
  const [selected, setSelected] = useState(params.get('plan') ?? '')
  const plan = available.find(item => item.code === selected) ?? available[0]
  return <section className="cabinet-workspace space-y-4">
    <h1>Подключение нового тарифа</h1>
    <Link to="/calculator/versioned">Рассчитать выгоду</Link>
    {tariffs.isPending && <p role="status">Загружаем тарифы…</p>}
    {tariffs.isError && <p role="alert">Не удалось загрузить тарифы.</p>}
    {tariffs.isSuccess && !plan && <p>Нет доступных тарифов.</p>}
    {plan && <>
      <label className="block">Тариф <select value={plan.code} onChange={event => setSelected(event.target.value)}>
        {available.map(item => <option key={item.code} value={item.code}>{item.name}</option>)}
      </select></label>
      <CheckoutForm key={`${plan.code}:${plan.version}`} plan={plan} business={business}
        initialSeats={plan.code === params.get('plan') ? Number(params.get('seats')) : 0}
        initialCategories={plan.code === params.get('plan') ? params.getAll('category') : []} />
    </>}
  </section>
}

function CheckoutForm({ plan, business, initialSeats, initialCategories }: {
  plan: Tariff; business: boolean; initialSeats: number; initialCategories: string[]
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
  const companies = useQuery({
    queryKey: ['tariff-checkout-companies', session?.id, after], queryFn: ({ signal }) => fetchCompanies(after, signal), enabled: business && Boolean(session),
  })
  const currentCompany = useQuery({
    queryKey: ['versioned-company-subscription', session?.id, company],
    queryFn: ({ signal }) => fetchCompanyTariff(Number(company), signal),
    enabled: business && Boolean(session && company),
  })
  const admins = companies.data?.filter(item => item.role === 'company_admin') ?? []
  const requiredSeats = admins.find(item => String(item.id) === company)?.required_seats ?? 1
  const next = companies.data?.[19]?.id
  const seatsValid = Number.isInteger(seats) && seats >= requiredSeats && seats <= 10000
  const quote = useQuery({
    queryKey: ['tariff-seat-quote', plan.code, plan.version, seats],
    queryFn: ({ signal }) => quoteSeats(plan.code, seats, signal), enabled: seatsValid,
  })
  const accepted = quote.data?.price_kopecks === confirmedPrice
  const allowed = categories.data?.items.filter(category => !business || category.available_to_business) ?? []
  const choices = [...new Set(selected)].filter(code => allowed.some(item => item.code === code))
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
    if (!personalDataConsent || !accepted || !quote.data || !choices.length || choices.length > plan.category_limit || business && (!company || !currentCompany.isSuccess || Boolean(currentCompany.data))) return
    mutation.mutate({
      plan_code: plan.code, tariff_version: plan.version, seats, categories: choices,
      company_id: business ? Number(company) : undefined, confirmed_price_minor: quote.data.price_kopecks,
      personal_data_consent: personalDataConsent, consent_version: checkoutConsentVersion,
    })
  }

  if (mutation.data) {
    return <div role="status">
      <p>{mutation.data.status === 'active' ? 'Тариф подключён.' : 'Тестовый платёж в обработке.'}</p>
      {mutation.data.current_period_end && <p>Доступ до {new Date(mutation.data.current_period_end).toLocaleDateString('ru-RU')}.</p>}
      <Link to={business ? '/business/subscription' : '/profile/subscription'}>Вернуться к подписке</Link>
    </div>
  }

  return <form className="space-y-4" onSubmit={submit}>
    {plan.is_assumption && <p>Цена и условия тарифа — допущение прототипа.</p>}
    {business && <div className="space-y-2">
      {companies.isPending && <p role="status">Загружаем компании…</p>}
      {companies.isError && <p role="alert">Не удалось загрузить компании.</p>}
      {companies.isSuccess && admins.length === 0 && <p>На этой странице нет компаний, в которых вы администратор.</p>}
      <label>Компания <select required value={company} disabled={mutation.isPending} onChange={event => {
        const id = event.target.value
        const minimum = admins.find(item => String(item.id) === id)?.required_seats ?? 1
        setCompany(id)
        setSeats(previous => Math.max(minimum, Number.isFinite(previous) ? previous : plan.included_seats))
        setConfirmedPrice(null)
      }}>
        <option value="">Выберите компанию</option>
        {admins.map(item => <option key={item.id} value={item.id}>{item.name}</option>)}
      </select></label>
      {company && currentCompany.isPending && <p role="status">Проверяем подписку компании…</p>}
      {currentCompany.isError && <p role="alert">Не удалось проверить действующую подписку компании.</p>}
      {currentCompany.data && <p>Действует тариф {currentCompany.data.tariff_name} на {currentCompany.data.seats} мест до {new Date(currentCompany.data.current_period_end).toLocaleDateString('ru-RU')}.</p>}
      {after > 0 && <button type="button" onClick={() => { setAfter(0); setCompany(''); setConfirmedPrice(null) }}>Первая страница</button>}
      {next && <button type="button" onClick={() => { setAfter(next); setCompany(''); setConfirmedPrice(null) }}>Следующая страница</button>}
    </div>}
    {plan.extra_seat_price_kopecks !== null && <div>
      <label>Число мест <input type="number" min={requiredSeats} max="10000" required value={Number.isFinite(seats) ? seats : ''}
        disabled={mutation.isPending} onChange={event => { setSeats(event.target.valueAsNumber); setConfirmedPrice(null) }} /></label>
      <p>В тариф включено {plan.included_seats} мест. Допместо стоит {money(plan.extra_seat_price_kopecks)} за 30 дней.</p>
      {business && company && <p>По составу компании требуется {requiredSeats} мест. Бухгалтеры в расчёт не входят.</p>}
    </div>}
    <fieldset className="space-y-1" disabled={mutation.isPending}>
      <legend>Выберите до {plan.category_limit} категорий</legend>
      {categories.isPending && <p role="status">Загружаем категории…</p>}
      {categories.isError && <p role="alert">Не удалось загрузить категории.</p>}
      {categories.isSuccess && allowed.length === 0 && <p>Нет доступных категорий.</p>}
      {allowed.map(item => <label key={item.code} className="flex gap-2">
        <input type="checkbox" checked={choices.includes(item.code)}
          disabled={!choices.includes(item.code) && choices.length >= plan.category_limit}
          onChange={event => {
            setSelected(event.target.checked ? [...choices, item.code] : choices.filter(code => code !== item.code))
            setConfirmedPrice(null)
          }} />
        {item.name}
      </label>)}
    </fieldset>
    {quote.isFetching && seatsValid && <p role="status">Рассчитываем стоимость…</p>}
    {quote.isError && <p role="alert">Цена для этого числа мест недоступна.</p>}
    {quote.data && <>
      <p>К оплате {money(quote.data.price_kopecks)} за 30 дней.</p>
      <p>Базовый бюджет {money(quote.data.base_budget_kopecks)}. Дополнительный бюджет {money(quote.data.extra_budget_kopecks)}.</p>
      <p>{business ? 'Разовая имитация оплаты. Доступ заканчивается через 30 дней.' :
        'Подписка продлевается каждые 30 дней. Автопродление можно отключить в кабинете, доступ сохранится до конца оплаченного периода.'}</p>
      <label className="flex gap-2"><input type="checkbox" required checked={accepted} disabled={mutation.isPending}
        onChange={event => setConfirmedPrice(event.target.checked ? quote.data.price_kopecks : null)} />Подтверждаю цену, выбранные категории и условия подписки</label>
      <label className="flex gap-2"><input type="checkbox" required checked={personalDataConsent} disabled={mutation.isPending}
        onChange={event => setPersonalDataConsent(event.target.checked)} />Соглашаюсь на обработку персональных данных для оформления и обслуживания подписки</label>
      <Link to="/terms#checkout-privacy">Условия обработки персональных данных при подключении тарифа</Link>
    </>}
    {mutation.isError && <p role="alert">{mutation.error.message}</p>}
    <button className="btn btn-primary" disabled={!personalDataConsent || !accepted || !quote.data || quote.isFetching ||
      !choices.length || choices.length > plan.category_limit || business && (!company || !currentCompany.isSuccess || Boolean(currentCompany.data)) || mutation.isPending}>
      {mutation.isPending ? 'Подключаем…' : 'Подключить с тестовой оплатой'}
    </button>
  </form>
}
