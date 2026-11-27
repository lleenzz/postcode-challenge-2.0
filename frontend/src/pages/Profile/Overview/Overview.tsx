import { Link } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { changeSubscription, exchangeUnusedBudget, loadBenefits, loadPlans, loadSummary } from '../../../api/subscription'
import CabinetSection from '../../shared/CabinetSection/CabinetSection'
import './Overview.scss'

const money = (minor: number) => (minor / 100).toLocaleString('ru-RU', { style: 'currency', currency: 'RUB' })
const date = (value: string) => new Date(value).toLocaleDateString('ru-RU')
const statuses = { active: 'Активна', trial: 'Пробный период', paused: 'На паузе', cancelled: 'Отменена', expired: 'Завершена', pending: 'Ожидает оплаты' }

export default function Overview() {
  const client = useQueryClient()
  const refresh = () => client.invalidateQueries({ queryKey: ['subscription'] })
  const pause = useMutation({ mutationFn: () => changeSubscription('pause'), onSuccess: refresh })
  const exchange = useMutation({ mutationFn: exchangeUnusedBudget, onSuccess: refresh })
  const summary = useQuery({ queryKey: ['subscription', 'summary'], queryFn: ({ signal }) => loadSummary(signal), retry: false })
  const sub = summary.data?.subscription
  const savings = summary.data && 'saved_minor' in summary.data ? summary.data : undefined
  const plans = useQuery({ queryKey: ['plans'], queryFn: ({ signal }) => loadPlans(signal), enabled: Boolean(sub), retry: false })
  const benefits = useQuery({ queryKey: ['benefits'], queryFn: ({ signal }) => loadBenefits(signal), enabled: Boolean(sub), retry: false })
  const plan = plans.data?.items.find(item => item.code === sub?.plan_code)

  return <CabinetSection title="Обзор" description="Тариф, экономия и остатки бонусов">
    <div className="cabinet-data profile-overview">
      {(summary.isPending || Boolean(sub) && (plans.isPending || benefits.isPending)) && <p role="status">Загружаем данные кабинета…</p>}
      {(summary.isError || plans.isError || benefits.isError) && <p role="alert">
        Не удалось загрузить данные. <button type="button" onClick={() => {
          if (summary.isError) void summary.refetch()
          if (plans.isError) void plans.refetch()
          if (benefits.isError) void benefits.refetch()
        }}>Повторить</button>
      </p>}
      {summary.isSuccess && !sub && !savings && <article className="cabinet-data__card">
        <h3>Подключите подписку</h3>
        <Link to="/profile/subscription">Выбрать тариф</Link>{' · '}<Link to="/calculator">Рассчитать выгоду</Link>
      </article>}
      {sub &&
        <article className="cabinet-data__card">
          <h3>{sub.tariff_name || plan?.name || 'Подписка'} · {statuses[sub.status]}</h3>
          <p>{money(sub.price_minor_snapshot)} {sub.tariff_version ? 'за 30 дней' : 'в месяц'}</p>
          {sub.pause_until && <p>Автовозобновление {date(sub.pause_until)}</p>}
          {!sub.pause_until && sub.access_until && <p>{sub.auto_renew ? 'Следующее списание' : 'Доступ до'} {date(sub.access_until)}</p>}
          <Link className="btn btn-outline" to="/profile/subscription">Управлять подпиской</Link>
        </article>}
      {(savings?.auto_pause_eligible || pause.isSuccess || exchange.isSuccess) && <article className="cabinet-data__card">
        <h3>Подписка без платных операций</h3>
        {savings?.auto_pause_eligible && !pause.isSuccess && !exchange.isSuccess && <>
          <p>Пауза начнётся по окончании оплаченного периода. При обмене остатки обоих бюджетов заменяются скидкой на одно продление хранения. По условиям прототипа скидка действует 30 дней и применяется отдельно от скидок тарифа.</p>
          <button type="button" disabled={pause.isPending || exchange.isPending} onClick={() => pause.mutate()}>Подтвердить паузу в конце периода</button>{' '}
          <button type="button" disabled={pause.isPending || exchange.isPending} onClick={() => exchange.mutate()}>Обменять остаток на продление хранения</button>
        </>}
        {pause.isSuccess && <p role="status">Пауза запланирована.</p>}
        {exchange.data && <p role="status">Скидка {money(exchange.data.amount_minor)} действует до {date(exchange.data.expires_at)} и применяется при заказе продлённого хранения.</p>}
        {(pause.isError || exchange.isError) && <p role="alert">Действие не выполнено. Обновите страницу и проверьте состояние подписки.</p>}
      </article>}
      {savings?.base_budget_remaining_minor != null && savings.extra_budget_remaining_minor != null &&
        <article className="cabinet-data__card">
          <h3>{savings.shared_budget ? 'Семейные бюджеты текущего периода' : 'Бюджеты текущего периода'}</h3>
          <p>Остаток базового бюджета <strong>{money(savings.base_budget_remaining_minor)}</strong></p>
          <p>Остаток дополнительного бюджета <strong>{money(savings.extra_budget_remaining_minor)}</strong></p>
        </article>}
      {savings &&
        <article className="cabinet-data__card profile-overview__savings">
          <h3>Моя выгода</h3>
          {sub?.period_start && sub.current_period_end && <p>Период личной подписки с {date(sub.period_start)} до {date(sub.current_period_end)}</p>}
          <p>{sub ? 'Всего сэкономили' : 'Семейные скидки за текущие периоды'} <strong>{money(savings.total_savings_minor)}</strong></p>
          {sub && <ul>
            <li>Скидки по личным бонусам {money(savings.saved_minor - savings.family_saved_minor)}</li>
            {savings.family_saved_minor > 0 && <li>Семейные скидки за текущие периоды {money(savings.family_saved_minor)}</li>}
            <li>Оплачено баллами {money(savings.spent_points_minor)}</li>
            <li>Стоимость тарифа для расчёта {money(savings.period_tariff_minor)}</li>
          </ul>}
          {sub && <p>Выгода с учётом тарифа <strong>{money(savings.net_savings_minor)}</strong></p>}
          <p>Доступно баллов {money(savings.points_balance_minor)}</p>
          {savings.points_next_expiry && <p>Ближайшее сгорание {date(savings.points_next_expiry)}</p>}
          <Link to="/profile/cashback">Посмотреть баллы</Link>{' · '}
          <Link to="/calculator">Рассчитать прогноз выгоды</Link>
        </article>}
      {sub &&
        <article className="cabinet-data__card profile-overview__benefits">
          <h3>Остатки бонусов</h3>
          {benefits.data?.items.length === 0 && <p>Доступных бонусов пока нет.</p>}
          {benefits.data?.items.map(item => <div className="profile-overview__benefit" key={item.id}>
            <h4>{item.name}</h4>
            {item.limit !== null && item.remaining !== null && <>
              {item.limit > 0 && <progress max={item.limit} value={item.limit - item.remaining} aria-label={item.name} />}
              <p>Использовано {item.limit - item.remaining} из {item.limit}. Осталось {item.remaining}.</p>
            </>}
            {item.remaining_cap_minor !== null && <p>Остаток по денежному лимиту {money(item.remaining_cap_minor)}</p>}
            {item.reset_at && <p>Дата сброса {date(item.reset_at)}</p>}
          </div>)}
          <Link to="/profile/benefits">Перейти к бонусам</Link>
        </article>}
    </div>
  </CabinetSection>
}
