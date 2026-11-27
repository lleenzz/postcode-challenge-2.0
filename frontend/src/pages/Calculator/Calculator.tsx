import { useDeferredValue, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import Header from '../../components/Header/Header'
import { AuthError, getCsrf } from '../../api/auth'
import { readJson } from '../../api/http'
import Dropdown from '../../components/Dropdown/Dropdown'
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
  bonuses: { code: string; name: string; amount_minor: number; monthly_cap_minor: number | null; monthly_count_limit: number | null; is_assumption: boolean }[]
}

interface Quote {
  plans: Estimate[]
  recommended_plan: string | null
  explanation: string
}

const money = (minor: number) => (minor / 100).toLocaleString('ru-RU', { style: 'currency', currency: 'RUB' })

async function request<T>(path: string, init: RequestInit) {
  const response = await fetch(`/api${path}`, init)
  if (!response.ok) throw new AuthError(response.status)
  return readJson<T>(response)
}

function Result({ plan, recommended, onSelect }: { plan: Estimate; recommended: boolean; onSelect?: (plan: string) => void }) {
  return (
    <article className={recommended ? "calculator__result calculator__result--recommended" : "calculator__result"}>
      <h3>{plan.name}{recommended && ' · Рекомендуем'}</h3>
      <p><strong>{money(plan.net_minor)} в месяц</strong> после оплаты подписки</p>
      <p>Бонусы {money(plan.total_minor)} · Подписка {money(plan.price_minor)}{plan.is_assumption && ' · Допущение'}</p>
      <p>{plan.payback_months === null ? 'При текущем объёме подписка не окупается.' : `Окупаемость при равномерном использовании: ${(plan.payback_months * 30).toLocaleString('ru-RU', { maximumFractionDigits: 1 })} дн.`}</p>
      <p>{plan.break_even_batches === null ? 'При таком наборе услуг окупаемость не достигается в пределах расчёта.' : `Порог окупаемости: ${plan.break_even_batches} × указанный месячный набор.`}</p>
      <details>
        <summary>Разбивка по бонусам</summary>
        <ul>{plan.bonuses.map(bonus => (
          <li key={bonus.code}>
            {bonus.name} — {money(bonus.amount_minor)}
            {bonus.monthly_cap_minor !== null && ` · до ${money(bonus.monthly_cap_minor)}`}
            {bonus.monthly_count_limit !== null && ` · до ${bonus.monthly_count_limit} использований`}
            {bonus.is_assumption && ' · Допущение'}
          </li>
        ))}</ul>
      </details>
      {onSelect ? <a className="btn btn-outline" href="#preorder" onClick={() => onSelect(plan.code)}>Выбрать {plan.name}</a>
        : plan.code === 'business'
        ? <p>Подключение Бизнеса появится в корпоративном кабинете.</p>
        : <Link className="btn btn-outline" to={`/profile/subscription?plan=${plan.code}`}>Подключить {plan.name}</Link>}
    </article>
  )
}

export default function Calculator({ embedded = false, ready = true, onSelect }: {
  embedded?: boolean
  ready?: boolean
  onSelect?: (plan: string) => void
}) {
  const path = embedded ? '/demand/calc' : '/calc'
  const Container = embedded ? 'section' : 'main'
  const Title = embedded ? 'h2' : 'h1'
  const [audience, setAudience] = useState('b2c')
  const [seats, setSeats] = useState(5)
  const [quantities, setQuantities] = useState<Record<string, number>>({})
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
        body: JSON.stringify({ audience, seats: audience === 'b2b' ? seats : 0, quantities: Object.fromEntries(services.map(({ code }) => [code, deferred[code] ?? 0])) }),
      })
    },
    enabled: ready && Boolean(catalog.data?.items.length),
    retry: false,
  })
  const error = catalog.error ?? quote.error

  return (
    <>
      {!embedded && <Header />}
      <Container className={embedded ? "calculator calculator--embedded" : "container calculator"} aria-labelledby="calculator-title">
        <Title id="calculator-title">Калькулятор выгоды</Title>
        <Link to="/calculator/versioned">Калькулятор новых тарифов</Link>
        <p>Укажите, сколько услуг вы используете в месяц, чтобы сравнить подписки.</p>
        {error instanceof AuthError && error.status === 401
          ? <p><Link to="/auth/login?return=calculator">Войдите, чтобы рассчитать выгоду</Link></p>
          : error && <p role="alert">Не удалось загрузить расчёт. Обновите страницу и попробуйте ещё раз.</p>}
        {catalog.isPending && <p role="status">Загружаем каталог…</p>}
        {catalog.data?.items.length === 0 && <p>Каталог услуг пока пуст.</p>}
        {!!catalog.data?.items.length && (
          <div className="calculator__layout">
            <div className="calculator__form">
              <fieldset className="calculator__inputs">
                <legend>Месячный объём</legend>
                <div className="calculator__audience">
                  <span>Для кого</span>
                  <Dropdown
                    options={[{ value: 'b2c', label: 'Для себя' }, { value: 'b2b', label: 'Для компании' }]}
                    value={audience}
                    onChange={value => { setAudience(value); setQuantities({}) }}
                    placeholder="Выберите аудиторию"
                  />
                </div>
                {audience === 'b2b' && <label>Количество мест
                  <input type="number" min="1" max="10000" value={seats} onChange={event => setSeats(Math.max(1, Math.min(10000, Math.trunc(Number(event.target.value)))))} />
                </label>}
                {services.map(service => (
                  <label key={service.code}>
                    {service.name}
                    <small title={`${service.source}, ${service.as_of}`}>{money(service.price_minor)} за ед.{service.is_assumption && ' · Допущение'}</small>
                    <input type="number" min="0" max="10000" value={quantities[service.code] ?? ''} placeholder="0"
                      onChange={event => setQuantities({ ...quantities, [service.code]: Math.max(0, Math.min(10000, Math.trunc(Number(event.target.value)))) })} />
                  </label>
                ))}
              </fieldset>
              <details>
                <summary>Как посчитано</summary>
                <p>Складываем скидки в пределах месячных лимитов и возврат баллами по демонстрационным ценам. Баллы оцениваем по курсу 1 балл за 1 ₽. Вычитаем стоимость подписки и дополнительных мест. Пробный период, партнёрские предложения и немонетарные бонусы не входят в расчёт.</p>
              </details>
            </div>
            <div className="calculator__output">
              {quote.isFetching && <p role="status">Пересчитываем…</p>}
              {quote.data && (
                <section aria-label="Результаты расчёта">
                  <p role="status">{quote.data.plans.length ? quote.data.explanation : 'Доступных тарифов сейчас нет.'}</p>
                  <div className="calculator__results">
                    {quote.data.plans.map(plan => <Result key={plan.code} plan={plan} recommended={plan.code === quote.data.recommended_plan} onSelect={onSelect} />)}
                  </div>
                </section>
              )}
            </div>
          </div>
        )}
      </Container>
    </>
  )
}
