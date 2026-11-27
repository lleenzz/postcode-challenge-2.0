import { Link } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { readJson } from '../../../api/http'
import './Subscription.scss'

interface PlanLimit {
  name: string
  count_limit: number | null
  monthly_cap_kopecks: number | null
  discount_percent: number | null
  storage_days: number | null
  is_assumption: boolean
}

interface Plan {
  name: string
  price_kopecks: number
  seats_included: number
  extra_seat_price_kopecks: number
  is_assumption: boolean
  limits: PlanLimit[]
}

const rubles = new Intl.NumberFormat('ru-RU', { style: 'currency', currency: 'RUB' })
const money = (kopecks: number) => rubles.format(kopecks / 100)

export default function Subscription() {
  const { data, isPending, isError } = useQuery({
    queryKey: ['business-plan'],
    queryFn: async ({ signal }) => {
      const response = await fetch('/api/business/plan', { signal })
      if (!response.ok) throw new Error('Не удалось загрузить тариф.')
      return readJson<Plan>(response)
    },
  })
  return (
    <section className="cabinet-workspace">
      <h1>Корпоративный тариф</h1>
      <Link to="/business/subscription/versioned">Подключение новых тарифов</Link>
      {isPending && <p role="status">Загружаем тариф…</p>}
      {isError && <p role="alert">Не удалось загрузить тариф.</p>}
      {data && (
        <>
          <h2>{data.name}</h2>
          {data.is_assumption && <p>Цена и условия тарифа — допущение.</p>}
          <p>{money(data.price_kopecks)} в месяц за {data.seats_included} мест.</p>
          <p>Дополнительное место — {money(data.extra_seat_price_kopecks)} в месяц.</p>
          <h3>Пакет лимитов</h3>
          {data.limits.length === 0 ? <p>Лимиты пока не заданы.</p> : (
            <ul>
              {data.limits.map(limit => (
                <li key={limit.name}>
                  <strong>{limit.name}</strong>
                  {limit.discount_percent !== null && ` · скидка ${limit.discount_percent}%`}
                  {limit.count_limit !== null && ` · до ${limit.count_limit} использований в месяц`}
                  {limit.monthly_cap_kopecks !== null && ` · до ${money(limit.monthly_cap_kopecks)} в месяц`}
                  {limit.storage_days !== null && ` · до ${limit.storage_days} дней`}
                  {limit.is_assumption && ' · допущение'}
                </li>
              ))}
            </ul>
          )}
        </>
      )}
    </section>
  )
}
