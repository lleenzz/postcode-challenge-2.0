import { useRef, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import Button from '../../../components/Button/Button'
import Checkbox from '../../../components/Checkbox/Checkbox'
import { changeSubscription, createSubscription, loadPlans, loadSubscription } from '../../../api/subscription'
import CabinetSection from '../../shared/CabinetSection/CabinetSection'
import './Subscription.scss'

const labels = { pending: 'Ожидает оплаты', trial: 'Пробный период', active: 'Действует', paused: 'На паузе', cancelled: 'Отменена', expired: 'Завершена' }
const money = (value: number) => (value / 100).toLocaleString('ru-RU', { style: 'currency', currency: 'RUB' })

export default function Subscription() {
  const client = useQueryClient()
  const [accepted, setAccepted] = useState(false)
  const [trial, setTrial] = useState(false)
  const key = useRef('')
  const plans = useQuery({ queryKey: ['plans'], queryFn: ({ signal }) => loadPlans(signal), retry: false })
  const current = useQuery({ queryKey: ['subscription'], queryFn: ({ signal }) => loadSubscription(signal), retry: false })
  const update = useMutation({ mutationFn: ({ action, days }: { action: 'pause' | 'resume' | 'cancel'; days?: number }) => changeSubscription(action, days), onSuccess: () => client.invalidateQueries({ queryKey: ['subscription'] }) })
  const purchase = useMutation({ mutationFn: () => {
    const plan = plans.data?.items[0]
    if (!plan) throw new Error('Тариф недоступен.')
    if (!key.current) key.current = crypto.randomUUID()
    return createSubscription(plan, trial, key.current)
  }, onSuccess: () => { key.current = ''; setAccepted(false); void client.invalidateQueries({ queryKey: ['subscription'] }) } })
  const plan = plans.data?.items[0]
  const subscription = current.data
  const error = plans.error ?? current.error ?? purchase.error ?? update.error

  return (
    <CabinetSection title="Подписка" description="Подключение и управление подпиской через API.">
      <div className="cabinet-data">
        {(plans.isPending || current.isPending) && <p role="status">Загружаем данные подписки…</p>}
        {error instanceof Error && <p className="cabinet-data__error" role="alert">{error.message}</p>}
        {subscription && (
          <article className="cabinet-data__card">
            <h3>{labels[subscription.status]}</h3>
            {subscription.access_until && <p>Доступ до {new Date(subscription.access_until).toLocaleDateString('ru-RU')}.</p>}
            <div className="cabinet-data__actions">
              {subscription.available_actions.includes('pause') && <Button text="Поставить на паузу" variant="btn-outline" onClick={() => update.mutate({ action: 'pause', days: 1 })} disabled={update.isPending} />}
              {subscription.available_actions.includes('resume') && <Button text="Возобновить" variant="btn-outline" onClick={() => update.mutate({ action: 'resume' })} disabled={update.isPending} />}
              {subscription.available_actions.includes('cancel') && <Button text="Отменить подписку" variant="btn-outline" onClick={() => update.mutate({ action: 'cancel' })} disabled={update.isPending} />}
            </div>
          </article>
        )}
        {plan && !subscription && (
          <article className="cabinet-data__card">
            <h3>{plan.name}</h3>
            <p>{money(plan.price_minor)} в месяц.</p>
            <p>{plan.cancellation}</p>
            {plan.is_assumption && <p>Демонстрационные условия: допущение.</p>}
            <Checkbox checked={trial} onChange={(event) => { setTrial(event.target.checked); setAccepted(false) }} label={`Начать с пробного периода на ${plan.trial_days} дней`} />
            <Checkbox checked={accepted} onChange={(event) => setAccepted(event.target.checked)} label="Принимаю цену, период списания и условия отмены." error={!accepted && purchase.isError} />
            <div className="cabinet-data__actions"><Button text={purchase.isPending ? 'Подключаем…' : 'Подключить'} variant="btn-blue" disabled={!accepted || purchase.isPending} onClick={() => purchase.mutate()} /></div>
          </article>
        )}
        {plans.isSuccess && !plan && <p>Доступных тарифов сейчас нет.</p>}
      </div>
    </CabinetSection>
  )
}
