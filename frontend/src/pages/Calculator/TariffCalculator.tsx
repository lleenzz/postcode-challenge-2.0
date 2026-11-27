import { useState, type FormEvent } from 'react'
import { useMutation, useQuery } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import Header from '../../components/Header/Header'
import { calculateEconomy, fetchCategories, fetchServices, fetchTariffs, money, type Calculation, type ForecastItem, type Mode, type PlannedOperation } from '../../api/economy'
import './Calculator.scss'

function kopecks(value: FormDataEntryValue | null) {
  return Math.round(Number(value ?? 0) * 100)
}

function checkoutLink(plan: ForecastItem, mode: Mode, seats: number) {
  const query = new URLSearchParams({ plan: plan.code, seats: String(seats) })
  for (const category of plan.categories) query.append('category', category)
  const path = mode === 'b2b' ? '/business/subscription/versioned' : '/profile/subscription/versioned'
  return `${path}?${query}`
}

export default function TariffCalculator() {
  const [mode, setMode] = useState<Mode>('b2c')
  const [submitted, setSubmitted] = useState<Calculation | null>(null)
  const [invalid, setInvalid] = useState('')
  const tariffs = useQuery({ queryKey: ['versioned-tariffs'], queryFn: ({ signal }) => fetchTariffs(signal) })
  const categories = useQuery({ queryKey: ['tariff-categories'], queryFn: ({ signal }) => fetchCategories(signal) })
  const services = useQuery({ queryKey: ['tariff-services'], queryFn: ({ signal }) => fetchServices(signal) })
  const forecast = useMutation({ mutationFn: calculateEconomy })
  const visibleServices = services.data?.items.filter(item => mode !== 'b2b' || item.available_to_business) ?? []
  const ready = tariffs.isSuccess && categories.isSuccess && services.isSuccess

  function calculate(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setInvalid('')
    const fields = new FormData(event.currentTarget)
    const operations: PlannedOperation[] = []
    for (const item of visibleServices) {
      const quantity = Number(fields.get(`quantity-${item.code}`))
      if (!quantity) continue
      const price = kopecks(fields.get(`price-${item.code}`))
      const ordinary = kopecks(fields.get(`ordinary-${item.code}`))
      if (price <= 0 || ordinary > price) {
        setInvalid(`Проверьте цену и обычную скидку для услуги «${item.name}».`)
        return
      }
      operations.push({ service: item.code, quantity, price_kopecks: price, ordinary_discount_kopecks: ordinary })
    }
    const input: Calculation = {
      mode, seats: mode === 'b2c' ? 1 : Number(fields.get('seats')),
      selected_tariff: String(fields.get('selected')), operations,
      layer1: {
        priority_visits: Number(fields.get('visits')),
        parcels_for_courier: Number(fields.get('parcels')),
        courier_call_price_kopecks: kopecks(fields.get('call-price')),
      },
    }
    setSubmitted(input)
    forecast.mutate(input)
  }

  return <>
    <Header />
    <main className="container calculator space-y-5">
      <h1>Калькулятор новых тарифов</h1>
      <p>Укажите объёмы за 30 дней. Стоимость тарифа и лимиты берутся из каталога.</p>
      {(tariffs.isPending || categories.isPending || services.isPending) && <p role="status">Загружаем каталог…</p>}
      {(tariffs.isError || categories.isError || services.isError) && <p role="alert">Не удалось загрузить каталог.</p>}
      {ready && <form className="space-y-4" onSubmit={calculate}>
        <label>Режим расчёта <select value={mode} onChange={event => { setMode(event.target.value as Mode); setSubmitted(null); forecast.reset() }}>
          <option value="b2c">Личный</option><option value="family">Семья</option><option value="b2b">Бизнес</option>
        </select></label>
        {mode !== 'b2c' && <label className="block">Число мест <input key={mode} name="seats" type="number" min="1" max="10000" defaultValue="5" required /></label>}
        <label className="block">Выбранный тариф <select key={mode} name="selected">
          <option value="">Сравнить все</option>
          {tariffs.data.items.filter(item => item.audience === mode).map(item => <option key={item.code} value={item.code}>{item.name}</option>)}
        </select></label>
        <fieldset className="space-y-2"><legend>Услуги</legend>
          {visibleServices.map(item => <fieldset key={item.code} className="calculator__result">
            <legend>{item.name}</legend>
            <div className="flex flex-wrap gap-3">
              <label>Количество <input name={`quantity-${item.code}`} type="number" min="0" max="10000" defaultValue="0" /></label>
              <label>Цена за единицу, ₽ <input name={`price-${item.code}`} type="number" min="0" max="10000000" step="0.01" /></label>
              <label>Обычная скидка, ₽ <input name={`ordinary-${item.code}`} type="number" min="0" max="10000000" step="0.01" /></label>
            </div>
          </fieldset>)}
        </fieldset>
        <fieldset className="flex flex-wrap gap-3"><legend>Сервисные привилегии</legend>
          <label>Приоритетные визиты <input name="visits" type="number" min="0" max="10000" defaultValue="0" /></label>
          {mode !== 'b2b' && <>
            <label>Посылки для пакетной доставки <input name="parcels" type="number" min="0" max="10000" defaultValue="0" /></label>
            <label>Цена одного вызова курьера, ₽ <input name="call-price" type="number" min="0" max="10000000" step="0.01" /></label>
          </>}
        </fieldset>
        <button className="btn btn-primary" disabled={forecast.isPending}>Рассчитать</button>
      </form>}
      {forecast.isPending && <p role="status">Рассчитываем выгоду…</p>}
      {invalid && <p role="alert">{invalid}</p>}
      {forecast.isError && <p role="alert">{forecast.error.message}</p>}
      {forecast.data && submitted && <section aria-label="Прогноз выгоды" className="space-y-3">
        {forecast.data.verdict === 'anti_sale' && <p>При этих условиях подписка не окупается.</p>}
        {forecast.data.verdict === 'downgrade' && <p>Более дешёвый тариф даёт положительную выгоду.</p>}
        {forecast.data.items.map(item => {
          const tariff = tariffs.data?.items.find(plan => plan.code === item.code)
          return <article key={item.code} className="calculator__result">
            <h2>{tariff?.name ?? item.code}{forecast.data?.recommended_tariff === item.code && ' · Рекомендуем'}</h2>
            <p>Цена {money(item.price_kopecks)}{tariff?.is_assumption && ' · Допущение'}</p>
            <p>Базовая экономия {money(item.base_savings_kopecks)} из {money(item.base_budget_kopecks)}.</p>
            <p>Прогноз дополнительных скидок {money(item.extra_savings_kopecks)} из {money(item.extra_budget_kopecks)}.</p>
            <p>Чистая выгода {money(item.net_savings_kopecks)}{item.payback_days !== null && ` · Окупаемость ${item.payback_days} дн.`}</p>
            {item.categories.length > 0 && <p>Категории: {item.categories.map(code => categories.data?.items.find(category => category.code === code)?.name ?? code).join(', ')}.</p>}
            {item.layer1 && <details><summary>Оценка сервисных привилегий</summary>
              <p>Экономия времени {item.layer1.visit_minutes_saved || item.layer1.employee_minutes_saved} мин.{submitted.mode === 'b2b' && ' рабочего времени'}</p>
              {item.layer1.courier_calls_avoided > 0 && <p>На {item.layer1.courier_calls_avoided} выз. курьера меньше. Оценка {money(item.layer1.courier_savings_estimate_kopecks)}.</p>}
              <p>{item.layer1.is_assumption && 'Допущение. '}{item.layer1.source}</p>
            </details>}
            {forecast.data?.verdict !== 'anti_sale' &&
              <Link className="btn btn-outline" to={checkoutLink(item, submitted.mode, submitted.seats)}>Условия подключения</Link>}
          </article>
        })}
      </section>}
    </main>
  </>
}
