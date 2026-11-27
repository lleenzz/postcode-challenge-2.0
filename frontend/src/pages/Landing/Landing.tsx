import { useEffect, useState } from 'react'
import { Link, useLocation } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import Header from '../../components/Header/Header'
import { loadPublicPlans, startVisit, track, type PublicPlan } from '../../api/demand'
import type { PlanBonus } from '../../api/subscription'
import Calculator from '../Calculator/Calculator'
import PreorderForm from './PreorderForm'
import './Landing.scss'

const money = (minor: number) => (minor / 100).toLocaleString('ru-RU', { style: 'currency', currency: 'RUB', maximumFractionDigits: 2, minimumFractionDigits: 0 })

function limits(bonus: PlanBonus) {
  const details = bonus.details
  if (details.pending_terms) return 'Условия уточняются'
  return [
    details.percent !== null && `${details.percent}%`,
    details.monthly_limit !== null && `до ${details.monthly_limit} раз в месяц`,
    details.monthly_cap_minor !== null && `до ${money(details.monthly_cap_minor)} в месяц`,
    details.extra_days !== null && `ещё ${details.extra_days} дн.`,
    details.free_calls !== undefined && `${details.free_calls} бесплатно в месяц`,
    details.discount_after_free_calls !== undefined && `затем скидка ${details.discount_after_free_calls}%`,
  ].filter(Boolean).join(' · ') || 'Условия в описании'
}

function PlanDetails({ plan, hypothesis, onSelect }: {
  plan: PublicPlan
  hypothesis?: number
  onSelect: (code: string) => void
}) {
  return (
    <article className="landing__plan">
      <h3>{plan.name}</h3>
      <p className="landing__price">{money(hypothesis ?? plan.price_minor)} <small>/ мес.</small></p>
      {hypothesis !== undefined && <p>Цена для оценки спроса. В кабинете — {money(plan.price_minor)} в месяц по условиям демо.</p>}
      {plan.is_assumption && <p className="landing__assumption">Допущение</p>}
      {plan.bonuses.length > 0 && <ul className="landing__highlights">
        {plan.bonuses.slice(0, 3).map(bonus => <li key={bonus.id}>{bonus.name}{bonus.is_assumption && ' · Допущение'}</li>)}
      </ul>}
      {plan.code === 'business' && plan.seats_included !== null && <p>
        Мест в пакете — {plan.seats_included}.
        {plan.extra_seat_price_minor !== null && ` Дополнительное место — ${money(plan.extra_seat_price_minor)} в месяц.`}
      </p>}
      <a className="btn btn-outline" href="#preorder" onClick={() => onSelect(plan.code)}>Выбрать {plan.name}</a>
      <details>
        <summary>Бонусы, лимиты и исключения</summary>
        <ul>{plan.bonuses.map(bonus => <li key={bonus.id}>
          <strong>{bonus.name}</strong> · {limits(bonus)}{bonus.is_assumption && ' · Допущение'}
          {bonus.exclusions && <p>{bonus.exclusions}</p>}
        </li>)}</ul>
        {!plan.bonuses.length && <p>Список бонусов пока пуст.</p>}
      </details>
    </article>
  )
}

export default function Landing() {
  const { search, hash } = useLocation()
  const [plan, setPlan] = useState('')
  const visit = useQuery({ queryKey: ['demand-visit', search], queryFn: () => startVisit(search), retry: false, staleTime: 5 * 60 * 1000, refetchOnWindowFocus: false })
  const catalog = useQuery({ queryKey: ['demand-plans'], queryFn: ({ signal }) => loadPublicPlans(signal), retry: false })
  useEffect(() => {
    if (hash === '#plans-title') document.getElementById('plans-title')?.scrollIntoView()
  }, [hash])
  const plans = catalog.data?.items ?? []
  const personal = plans.filter(item => item.code !== 'business')
  const business = plans.find(item => item.code === 'business')
  const bonuses = new Map(personal.flatMap(item => item.bonuses.map(bonus => [bonus.code, bonus.name] as const)))
  const emit = (event: 'plan_select' | 'cta_click', code?: string) => {
    if (visit.data) track(event, code)
    else if (visit.isPending) void visit.refetch({ cancelRefetch: false }).then(result => { if (result.data) track(event, code) }).catch(() => undefined)
  }
  const select = (code: string) => {
    setPlan(code)
    if (code) emit('plan_select', code)
  }
  const choose = (code: string) => { select(code); emit('cta_click', code) }

  return (
    <>
      <a href="#main" className="landing__skip">К основному содержанию</a>
      <Header />
      <main id="main" className="landing" tabIndex={-1}>
        <section className="landing__hero">
          <div className="landing__wrap landing__hero-layout">
            <div>
              <h1>Почта Премиум</h1>
              <p>Подписка на услуги Почты со скидками и бонусами. Узнайте, сколько можно сэкономить на ваших отправлениях.</p>
              <div className="landing__actions">
                <a className="btn btn-blue" href="#savings" onClick={() => emit('cta_click')}>Рассчитать выгоду</a>
                <a className="btn btn-outline" href="#preorder" onClick={() => emit('cta_click')}>Записаться</a>
              </div>
            </div>
            <div className="landing__hero-guide rounded-post-card">
              <h2>Что входит в подписку</h2>
              <ul>
                <li>Скидки на почтовые услуги</li>
                <li>Почтовый кэшбэк баллами</li>
                <li>Дополнительные преимущества по тарифу</li>
              </ul>
              <a href="#plans-title">Сравнить тарифы</a>
            </div>
          </div>
        </section>
        <div className="landing__wrap landing__content">
          <div id="savings"><Calculator embedded ready={!visit.isPending} onSelect={choose} /></div>
          <section aria-labelledby="plans-title">
            <h2 id="plans-title">Тарифы для себя</h2>
            <p>Цены и бонусы — допущения прототипа.</p>
            {catalog.isPending && <p role="status">Загружаем тарифы…</p>}
            {catalog.isError && <p role="alert">Не удалось загрузить тарифы. <button type="button" onClick={() => void catalog.refetch()}>Повторить</button></p>}
            {catalog.data && !personal.length && <p>Личные тарифы пока недоступны.</p>}
            {!!personal.length && <>
              <div className="landing__grid">
                {personal.map(item => <PlanDetails key={item.code} plan={item} hypothesis={item.code === 'standard' ? visit.data?.standard_price_minor : undefined} onSelect={choose} />)}
              </div>
              <div className="landing__table" tabIndex={0} role="region" aria-label="Сравнение личных тарифов">
                <table>
                  <caption>Сравнение бонусов и лимитов</caption>
                  <thead><tr><th scope="col">Бонус</th>{personal.map(item => <th key={item.code} scope="col">{item.name}</th>)}</tr></thead>
                  <tbody>
                  <tr><th scope="row">Демо-подписка, в месяц</th>{personal.map(item => <td key={item.code}>{money(item.price_minor)}</td>)}</tr>
                  <tr><th scope="row">Пробный период</th>{personal.map(item => <td key={item.code}>{item.trial_days ? `${item.trial_days} дн.` : '—'}</td>)}</tr>
                  {Array.from(bonuses, ([code, name]) => (
                    <tr key={code}><th scope="row">{name}</th>{personal.map(item => {
                      const bonus = item.bonuses.find(value => value.code === code)
                      return <td key={item.code}>{bonus ? limits(bonus) : '—'}</td>
                    })}</tr>
                  ))}
                  </tbody>
                </table>
              </div>
            </>}
          </section>
          <section aria-labelledby="business-title">
            <h2 id="business-title">Для бизнеса</h2>
            <p>Подписка с общими лимитами для команды.</p>
            {business ? <PlanDetails plan={business} onSelect={choose} /> : catalog.data && <p>Тариф «Бизнес» пока недоступен.</p>}
          </section>
          <section className="landing__steps">
            <h2>Как это работает</h2>
            <ol>
              <li>Посчитайте выгоду и сравните ограничения тарифов.</li>
              <li>Оставьте предзапись или оформите демо-подписку в кабинете.</li>
              <li>После подключения активируйте нужные бонусы в пределах лимитов.</li>
            </ol>
            <Link to="/auth/login?return=subscription" onClick={() => emit('cta_click')}>Посмотреть условия пробного периода</Link>
          </section>
          <section className="landing__faq">
            <h2>Частые вопросы</h2>
            <details><summary>Сколько стоит подписка?</summary><p>Оплата имитируется каждый месяц. Цена зависит от выбранного тарифа и показывается перед подтверждением в личном кабинете.</p></details>
            <details><summary>Будут ли списания после предзаписи?</summary><p>Предзапись фиксирует интерес к тарифу. Для подключения нужно отдельно подтвердить условия в личном кабинете.</p></details>
            <details><summary>Как отказаться от подписки?</summary><p>Отключите продление в разделе «Подписка». Доступ сохранится до конца текущего периода.</p></details>
          </section>
          {visit.isError && <p role="alert">Не удалось загрузить условия предзаписи. <button type="button" onClick={() => void visit.refetch()}>Повторить</button></p>}
          <PreorderForm plans={plans} plan={plan} onPlan={select} version={visit.data?.consent_version} />
        </div>
      </main>
      <footer className="landing__footer"><div className="landing__wrap"><Link to="/terms">Условия подписки и политика обработки данных</Link></div></footer>
    </>
  )
}
