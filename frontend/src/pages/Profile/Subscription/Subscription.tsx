import { Link, useSearchParams } from 'react-router-dom'
import { useRef, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import Button from '../../../components/Button/Button'
import Checkbox from '../../../components/Checkbox/Checkbox'
import { changeSubscription, confirmPlanChange, createSubscription, loadPlanQuote, loadPlans, loadSubscription } from '../../../api/subscription'
import type { PaymentScenario, Plan, PlanQuote } from '../../../api/subscription'
import CabinetSection from '../../shared/CabinetSection/CabinetSection'
import SubscriptionCategories from './SubscriptionCategories'
import './Subscription.scss'

const labels = { pending: 'Ожидает оплаты', trial: 'Пробный период', active: 'Действует', paused: 'На паузе', cancelled: 'Отменена', expired: 'Завершена' }
const money = (value: number) => (value / 100).toLocaleString('ru-RU', { style: 'currency', currency: 'RUB' })

function PlanTerms({ plan }: { plan: Plan }) {
  return (
    <>
      <p>{money(plan.price_minor)} в месяц. {plan.is_assumption && 'Условия тарифа — допущение.'}</p>
      <p>{plan.cancellation}</p>
      <ul>
        {plan.bonuses.map(({ id, code, name, details, exclusions }) => (
          <li key={id}>
            {name}
            {details.free_calls != null && ` · первые ${details.free_calls} бесплатно, затем скидка ${details.discount_after_free_calls}%`}
            {details.free_calls == null && details.percent != null && ` · ${details.percent}%`}
            {details.monthly_limit != null && ` · до ${details.monthly_limit} за период`}
            {details.extra_days != null && ` · +${details.extra_days} дн.`}
            {details.monthly_cap_minor != null && ` · до ${money(details.monthly_cap_minor)} за период`}
            {details.pending_terms?.length ? ' · Условия уточняются' : ` · ${exclusions}`}
            {code === 'partner_offers' && ' · Допущение'}
          </li>
        ))}
      </ul>
    </>
  )
}

export default function Subscription() {
  const client = useQueryClient()
  const [params] = useSearchParams()
  const [selectedCode, setSelectedCode] = useState(params.get('plan') ?? '')
  const [acceptedOffer, setAcceptedOffer] = useState('')
  const [step, setStep] = useState<'plan' | 'terms' | 'payment' | 'result'>('plan')
  const [trial, setTrial] = useState(false)
  const [scenario, setScenario] = useState<PaymentScenario>('tok_success')
  const [action, setAction] = useState<'pause' | 'resume' | 'cancel' | null>(null)
  const [days, setDays] = useState(1)
  const attempt = useRef<{ payload: string; key: string } | null>(null)
  const plans = useQuery({ queryKey: ['plans'], queryFn: ({ signal }) => loadPlans(signal), retry: false })
  const current = useQuery({ queryKey: ['subscription'], queryFn: ({ signal }) => loadSubscription(signal), retry: false, refetchInterval: ({ state }) => state.data?.status === 'pending' ? 5000 : false })
  const subscription = current.data
  const currentPlan = plans.data?.items.find(({ code }) => code === subscription?.plan_code)
  const canJoin = current.isSuccess && (!subscription || subscription.status === 'expired' || subscription.status === 'cancelled')
  const canSwitch = subscription?.status === 'active' && !subscription.tariff_version
  const options = plans.data?.items.filter(({ code }) => !canSwitch || code !== subscription.plan_code) ?? []
  const plan = options.find(({ code }) => code === selectedCode)
  const quote = useQuery({
    queryKey: ['plan-quote', subscription?.id, subscription?.plan_code, subscription?.access_until, plan?.code],
    queryFn: ({ signal }) => loadPlanQuote(plan?.code ?? '', signal),
    enabled: canSwitch && Boolean(plan),
    retry: false,
  })
  const offer = canSwitch ? quote.data?.quote : plan && JSON.stringify([plan.code, plan.price_minor, plan.terms_version, trial])
  const accepted = Boolean(offer && offer === acceptedOffer)
  const refresh = () => Promise.all([
    client.invalidateQueries({ queryKey: ['subscription'] }),
    client.invalidateQueries({ queryKey: ['benefits'] }),
    client.invalidateQueries({ queryKey: ['payments'] }),
    client.invalidateQueries({ queryKey: ['plan-quote'] }),
  ])
  const update = useMutation({ mutationFn: ({ action, days }: { action: 'pause' | 'resume' | 'cancel'; days?: number }) => changeSubscription(action, days), onSuccess: (_, { action }) => {
    setAction(null)
    if (action === 'cancel') setStep('plan')
    return refresh()
  } })
  const submit = useMutation({
    mutationFn: ({ selected, priceQuote, tryFirst }: { selected: Plan; priceQuote?: PlanQuote; tryFirst: boolean }) => {
      const payload = JSON.stringify([selected.code, selected.price_minor, selected.terms_version, priceQuote?.quote, tryFirst, scenario])
      if (attempt.current?.payload !== payload) attempt.current = { payload, key: crypto.randomUUID() }
      return priceQuote
        ? confirmPlanChange(priceQuote, attempt.current.key)
        : createSubscription(selected, tryFirst, attempt.current.key, scenario)
    },
    onSuccess: (_, variables) => {
      if (!variables.priceQuote) setStep('result')
      attempt.current = null
      setAcceptedOffer('')
      setSelectedCode('')
      return refresh()
    },
  })
  const error = plans.error ?? current.error ?? submit.error ?? update.error

  return (
    <CabinetSection title="Подписка" description="Подключение и управление подпиской.">
      <div className="cabinet-data">
        {canJoin && <Link to="/profile/subscription/versioned">Подключение новых тарифов</Link>}
        {subscription?.status === 'cancelled' && <p>Можно подключить новый тариф сейчас. Он заменит отменённую подписку после подключения.</p>}
        {(plans.isPending || current.isPending) && <p role="status">Загружаем данные подписки…</p>}
        {error instanceof Error && <p className="cabinet-data__error" role="alert">{error.message}</p>}
        {subscription && (
          <article className="cabinet-data__card">
            <h3>{subscription.tariff_name || currentPlan?.name || 'Подписка'} · {labels[subscription.status]}</h3>
            {subscription.access_until && <p>Доступ до {new Date(subscription.access_until).toLocaleDateString('ru-RU')}.</p>}
            <div className="cabinet-data__actions">
              {subscription.available_actions.includes('pause') && <Button text="Поставить на паузу" variant="btn-outline" onClick={() => setAction('pause')} disabled={update.isPending || submit.isPending} />}
              {subscription.available_actions.includes('resume') && <Button text={subscription.pause_effective_at ? "Отменить паузу" : "Возобновить"} variant="btn-outline" onClick={() => setAction('resume')} disabled={update.isPending} />}
              {subscription.available_actions.includes('cancel') && <Button text="Отменить подписку" variant="btn-outline" onClick={() => setAction('cancel')} disabled={update.isPending || submit.isPending} />}
            </div>
            {subscription.status === 'pending' && <p role="status">Ожидаем результат тестовой оплаты. Статус обновится автоматически.</p>}
            {subscription.pause_effective_at && <p>Пауза начнётся {new Date(subscription.pause_effective_at).toLocaleDateString('ru-RU')}.</p>}
            {subscription.pause_until && <p>Автовозобновление {new Date(subscription.pause_until).toLocaleString('ru-RU')}.</p>}
            {action && <form onSubmit={event => { event.preventDefault(); if (!update.isPending) update.mutate({ action, days: subscription.tariff_version ? undefined : days }) }}>
              <h4>{action === 'pause' ? 'Подтвердите паузу' : action === 'cancel' ? 'Подтвердите отмену подписки' : subscription.pause_effective_at ? 'Подтвердите отмену паузы' : 'Подтвердите возобновление'}</h4>
              {action === 'pause' && subscription.tariff_version && <p>Доступ и бюджеты сохранятся до конца оплаченного периода. Следующее списание отключится.</p>}
              {action === 'pause' && !subscription.tariff_version && <>
                <p>На паузе списания и бонусы недоступны.{currentPlan && ` Лимит — одна пауза за ${currentPlan.pause_window_months} мес.`}</p>
                <label>Длительность паузы в днях <input type="number" min={1} max={currentPlan?.pause_max_days} required value={days} onChange={event => setDays(event.target.valueAsNumber || 1)} /></label>
              </>}
              {action === 'resume' && subscription.tariff_version && subscription.status === 'paused' &&
                <p>Тестовая оплата {money(subscription.price_minor_snapshot)} откроет новый период на 30 дней.</p>}
              {action === 'cancel' && <p>Новых списаний не будет. {subscription.access_until && `Текущий период заканчивается ${new Date(subscription.access_until).toLocaleDateString('ru-RU')}.`}</p>}
              <button disabled={update.isPending} type="submit">Подтвердить</button>
              <button disabled={update.isPending} type="button" onClick={() => setAction(null)}>Назад</button>
            </form>}
          </article>
        )}
        {subscription?.tariff_version && subscription.status === 'active' && <SubscriptionCategories key={subscription.id} />}
        {step === 'result' && subscription && <p role="status">
          {subscription.status === 'pending' ? 'Платёж принят в обработку.' : canJoin ? 'Подключение не завершено.' : 'Подписка подключена.'}
        </p>}
        {step === 'result' && canJoin && <button type="button" onClick={() => setStep('plan')}>Начать заново</button>}
        {(canSwitch || canJoin && step !== 'result') && options.length > 0 && (
          <article className="cabinet-data__card">
            {(canSwitch || step === 'plan') && <label>
              {canSwitch ? 'Новый тариф' : 'Тариф'}
              <select value={plan?.code ?? ''} onChange={(event) => { setSelectedCode(event.target.value); setAcceptedOffer(''); setTrial(false); submit.reset() }} disabled={submit.isPending || update.isPending}>
                <option value="">Выберите тариф</option>
                {options.map((offer) => <option value={offer.code} key={offer.id}>{offer.name} · {money(offer.price_minor)} в месяц</option>)}
              </select>
            </label>}
            {canJoin && step === 'plan' && <button type="button" disabled={!plan} onClick={() => setStep('terms')}>Посмотреть условия</button>}
            {plan && (canSwitch || step === 'terms' || step === 'payment') && (
              <>
                <PlanTerms plan={plan} />
                {canJoin && step === 'terms' && plan.trial_days > 0 && <Checkbox checked={trial} onChange={(event) => { setTrial(event.target.checked); setAcceptedOffer('') }} label={`Начать с пробного периода на ${plan.trial_days} дней`} />}
                {canJoin && <>
                  <p>Первое списание {trial ? `через ${plan.trial_days} дн. после подключения` : 'при подключении'}.</p>
                  <Link to="/terms#offer">Условия демонстрационной оферты</Link>
                  {!trial && step === 'payment' && <label>Сценарий тестовой оплаты
                    <select value={scenario} disabled={submit.isPending} onChange={event => { setScenario(event.target.value as PaymentScenario); submit.reset() }}>
                      <option value="tok_success">Успешная оплата</option>
                      <option value="tok_fail_card_declined">Отказ в оплате</option>
                      <option value="tok_pending">Ожидание подтверждения</option>
                    </select>
                  </label>}
                </>}
                {canSwitch && quote.isFetching && <p role="status">Рассчитываем смену тарифа…</p>}
                {canSwitch && quote.isError && <p role="alert">Не удалось рассчитать смену тарифа.</p>}
                {canSwitch && quote.data && (
                  <>
                    <p>{quote.data.adjustment_minor < 0 ? 'Демонстрационный возврат' : 'К доплате сейчас'} {money(Math.abs(quote.data.adjustment_minor))} за {quote.data.days_remaining} дн.</p>
                    <p>Следующее списание {money(quote.data.price_minor)} · {new Date(quote.data.renews_at).toLocaleDateString('ru-RU')}.</p>
                    <p>Использование общих бонусов учитывается до конца текущего периода.</p>
                  </>
                )}
                {(canSwitch || step === 'terms') && <Checkbox checked={accepted} onChange={(event) => setAcceptedOffer(event.target.checked ? offer ?? '' : '')} label="Принимаю цену, период списания и условия отмены." />}
                <div className="cabinet-data__actions">
                  {canJoin && step === 'terms' && <button type="button" disabled={!accepted} onClick={() => setStep('payment')}>Перейти к оплате</button>}
                  {canJoin && <button type="button" disabled={submit.isPending} onClick={() => setStep(step === 'payment' ? 'terms' : 'plan')}>Назад</button>}
                  {(canSwitch || step === 'payment') && <Button
                    text={canSwitch ? 'Подтвердить смену тарифа' : 'Подключить'}
                    variant="btn-blue"
                    disabled={!accepted || submit.isPending || update.isPending || (canSwitch && (!quote.data || quote.isFetching || quote.isError))}
                    onClick={() => submit.mutate({ selected: plan, priceQuote: canSwitch ? quote.data : undefined, tryFirst: trial })}
                  />}
                  {canSwitch && <Button text="Обновить расчёт" variant="btn-outline" onClick={() => { setAcceptedOffer(''); submit.reset(); void quote.refetch() }} disabled={quote.isFetching || submit.isPending} />}
                </div>
              </>
            )}
          </article>
        )}
        {plans.isSuccess && plans.data.items.length === 0 && <p>Доступных тарифов сейчас нет.</p>}
      </div>
    </CabinetSection>
  )
}
