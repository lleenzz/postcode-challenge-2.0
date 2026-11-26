import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { getCsrf, loadSession } from '../../../api/auth'
import { readJson } from '../../../api/http'
import './Overview.scss'

interface Company { id: number; name: string; role: string }
interface Usage {
  budget: {
    company_remaining_minor: number
    department_remaining_minor: number | null
    employee_remaining_minor: number | null
  }
  catalog: { code: string; name: string; price_minor: number }[]
}
interface Receipt { id: number; charged_minor: number; saved_minor: number }

const base = '/api/business/companies'
const rubles = new Intl.NumberFormat('ru-RU', { style: 'currency', currency: 'RUB' })
const money = (minor: number) => rubles.format(minor / 100)

async function get<T>(path: string, signal: AbortSignal) {
  const response = await fetch(path, { signal })
  if (!response.ok) throw new Error('Не удалось загрузить данные компании.')
  return readJson<T>(response)
}

function DemoUsage({ company, user }: { company: string; user: number }) {
  const client = useQueryClient()
  const [service, setService] = useState('shipping')
  const [attempt, setAttempt] = useState<{ service: string; key: string }>()
  const queryKey = ['corporate-usage', user, company]
  const usage = useQuery({
    queryKey,
    queryFn: ({ signal }) => get<Usage>(`${base}/${company}/usage`, signal),
  })
  const operation = useMutation({
    mutationFn: async ({ service, key }: { service: string; key: string }) => {
      const { token } = await getCsrf()
      const response = await fetch(`${base}/${company}/usage`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': token, 'Idempotency-Key': key },
        body: JSON.stringify({ service, quantity: 1 }),
      })
      if (response.status === 409) throw new Error('Операция не выполнена. Проверьте остаток лимита.')
      if (!response.ok) throw new Error('Не удалось провести операцию.')
      return readJson<Receipt>(response)
    },
    onSuccess: async () => {
      setAttempt(undefined)
      await client.invalidateQueries({ queryKey })
    },
  })
  if (usage.isPending) return <p role="status">Загружаем остатки…</p>
  if (usage.isError) return <p role="alert">{usage.error.message}</p>
  const { budget, catalog } = usage.data
  const selected = catalog.find(item => item.code === service)
  return (
    <div className="space-y-3">
      <h2>Остатки на месяц</h2>
      <p>Компания · {money(budget.company_remaining_minor)}</p>
      {budget.department_remaining_minor !== null && <p>Отдел · {money(budget.department_remaining_minor)}</p>}
      {budget.employee_remaining_minor !== null && <p>Личный лимит · {money(budget.employee_remaining_minor)}</p>}
      <h2>Пробная операция</h2>
      <label className="block">Услуга <select disabled={operation.isPending} value={service} onChange={event => {
        setService(event.target.value)
        setAttempt(undefined)
        operation.reset()
      }}>
        {catalog.map(item => <option value={item.code} key={item.code}>{item.name}</option>)}
      </select></label>
      {selected && <p>Цена до скидки {money(selected.price_minor)}. Цена и скидка демонстрационные.</p>}
      <button type="button" disabled={!selected || operation.isPending} onClick={() => {
        const request = attempt ?? { service, key: crypto.randomUUID() }
        setAttempt(request)
        operation.mutate(request)
      }}>Записать пробную операцию</button>
      {operation.isError && <p role="alert">{operation.error.message}</p>}
      {operation.data && <p role="status">Расход {money(operation.data.charged_minor)} · Экономия {money(operation.data.saved_minor)}</p>}
    </div>
  )
}

export default function Overview() {
  const { data: session } = useQuery({ queryKey: ['session'], queryFn: ({ signal }) => loadSession(signal), retry: false })
  const [company, setCompany] = useState('')
  const [after, setAfter] = useState(0)
  const companies = useQuery({
    queryKey: ['business-companies', session?.id, after],
    enabled: !!session,
    queryFn: ({ signal }) => get<Company[]>(`${base}?after=${after}`, signal),
  })
  const next = companies.data?.[19]?.id
  return (
    <section className="space-y-4">
      <h1>Корпоративный кабинет</h1>
      {companies.isPending && <p role="status">Загружаем компании…</p>}
      {companies.isError && <p role="alert">{companies.error.message}</p>}
      {companies.data?.length === 0 && <p>На этой странице нет компаний.</p>}
      <label className="block">Компания <select value={company} onChange={event => setCompany(event.target.value)}>
        <option value="">Выберите компанию</option>
        {companies.data?.filter(item => item.role !== 'company_accountant').map(item => <option key={item.id} value={item.id}>{item.name}</option>)}
      </select></label>
      {after > 0 && <button type="button" onClick={() => { setCompany(''); setAfter(0) }}>К началу списка</button>}
      {next && <button type="button" onClick={() => { setCompany(''); setAfter(next) }}>Следующие компании</button>}
      {session && company && <DemoUsage key={`${session.id}:${company}`} company={company} user={session.id} />}
    </section>
  )
}
