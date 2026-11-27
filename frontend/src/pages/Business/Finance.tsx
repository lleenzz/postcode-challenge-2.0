import { selectConsultationCompany } from '../../components/Consultation/company'
import { useState, type ReactNode } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { getCsrf, loadSession } from '../../api/auth'
import { readJson } from '../../api/http'
import Pagination from '../../components/Pagination/Pagination'

interface Company { id: number; name: string; role: string }
interface Invoice { id: number; month: string; amount_minor: number; status: 'issued' | 'paid'; has_act: boolean }
interface Report { user_id: number | null; operations: number; charged_minor: number; saved_minor: number }
interface Key { id: number; scopes: string[]; revoked_at: string | null }

const base = '/api/business/companies'
const money = (minor: number) => (minor / 100).toLocaleString('ru-RU', { style: 'currency', currency: 'RUB' })
const monthNow = () => new Date().toLocaleDateString('sv-SE', { timeZone: 'Europe/Moscow', year: 'numeric', month: '2-digit' })

async function get<T>(path: string, signal: AbortSignal) {
  const response = await fetch(path, { signal })
  if (!response.ok) throw new Error('Не удалось загрузить данные компании.')
  return readJson<T>(response)
}

async function mutate<T>(path: string, method: string, payload?: object, idempotency?: string): Promise<T | undefined> {
  const { token } = await getCsrf()
  const response = await fetch(path, {
    method,
    headers: {
      'X-CSRF-Token': token,
      ...(payload && { 'Content-Type': 'application/json' }),
      ...(idempotency && { 'Idempotency-Key': idempotency }),
    },
    body: payload && JSON.stringify(payload),
  })
  if (!response.ok) throw new Error('Операция не выполнена. Проверьте права доступа и повторите попытку.')
  if (response.status !== 204) return readJson<T>(response)
}

export function CompanyFinance({ title, admin = false, children }: {
  title: string
  admin?: boolean
  children: (path: string, user: number, canManage: boolean) => ReactNode
}) {
  const { data: session } = useQuery({ queryKey: ['session'], queryFn: ({ signal }) => loadSession(signal), retry: false })
  const [company, setCompanyID] = useState('')
  const [after, setAfter] = useState(0)
  const companies = useQuery({
    queryKey: ['business-companies', session?.id, after],
    enabled: !!session,
    queryFn: ({ signal }) => get<Company[]>(`${base}?after=${after}`, signal),
  })
  function setCompany(value: string) {
    setCompanyID(value)
    if (session) selectConsultationCompany(session.id, companies.data?.find(item => String(item.id) === value))
  }
  const next = companies.data?.[19]?.id
  const visible = companies.data?.filter(item => item.role === 'company_admin' || !admin && item.role === 'company_accountant')
  return <section className="cabinet-workspace space-y-4">
    <h1>{title}</h1>
    {companies.isPending && <p role="status">Загружаем компании…</p>}
    {companies.isError && <p role="alert">{companies.error.message}</p>}
    {visible?.length === 0 && <p>На этой странице нет доступных компаний.</p>}
    <label className="block">Компания <select value={company} onChange={event => setCompany(event.target.value)}>
      <option value="">Выберите компанию</option>
      {visible?.map(item => <option key={item.id} value={item.id}>{item.name}</option>)}
    </select></label>
    {after > 0 && <button type="button" onClick={() => { setCompany(''); setAfter(0) }}>К началу списка</button>}
    {next && <button type="button" onClick={() => { setCompany(''); setAfter(next) }}>Следующие компании</button>}
    {session && company && children(`${base}/${company}`, session.id, visible?.some(item => String(item.id) === company && item.role === 'company_admin') ?? false)}
  </section>
}

export function InvoiceList({ path, user, canManage }: { path: string; user: number; canManage: boolean }) {
  const client = useQueryClient()
  const [pages, setPages] = useState([0])
  const [paymentKeys] = useState(() => new Map<number, string>())
  const before = pages[pages.length - 1]
  const queryKey = ['corporate-invoices', user, path]
  const invoices = useQuery({
    queryKey: [...queryKey, before],
    queryFn: ({ signal }) => get<Invoice[]>(`${path}/invoices${before ? `?before=${before}` : ''}`, signal),
  })
  const action = useMutation({
    mutationFn: (id: number | null) => {
      if (id === null) return mutate<Invoice>(`${path}/invoices`, 'POST')
      const key = paymentKeys.get(id) ?? crypto.randomUUID()
      paymentKeys.set(id, key)
      return mutate<Invoice>(`${path}/invoices/${id}/pay`, 'POST', undefined, key)
    },
    onSuccess: async () => {
      setPages([0])
      await client.invalidateQueries({ queryKey })
    },
  })
  const next = invoices.data?.[19]?.id
  return <div className="space-y-3">
    {canManage && <button type="button" disabled={action.isPending} onClick={() => action.mutate(null)}>Выставить счёт за текущий месяц</button>}
    {invoices.isPending && <p role="status">Загружаем счета…</p>}
    {invoices.isError && <p role="alert">{invoices.error.message}</p>}
    {action.isError && <p role="alert">{action.error.message}</p>}
    {action.data && <p role="status">Счёт №{action.data.id} {action.data.status === 'paid' ? 'оплачен (имитация)' : 'выставлен'}.</p>}
    {invoices.data?.length === 0 && <p>Счетов пока нет.</p>}
    <ul>{invoices.data?.map(invoice => <li className="space-x-2" key={invoice.id}>
      <span>№{invoice.id} · {invoice.month} · {money(invoice.amount_minor)} · {invoice.status === 'paid' ? 'Оплачен (имитация)' : 'Выставлен'}</span>
      <a href={`${path}/invoices/${invoice.id}/html`} target="_blank" rel="noreferrer">Открыть HTML-счёт</a>
      {invoice.has_act && <a href={`${path}/invoices/${invoice.id}/act`} target="_blank" rel="noreferrer">Открыть акт</a>}
      {canManage && invoice.status === 'issued' && <button type="button" disabled={action.isPending} onClick={() => action.mutate(invoice.id)}>Имитировать оплату</button>}
    </li>)}</ul>
    <Pagination previous={pages.length > 1 ? () => setPages(pages.slice(0, -1)) : undefined}
      next={next ? () => setPages([...pages, next]) : undefined} />
  </div>
}

export function CompanyReport({ path, user }: { path: string; user: number }) {
  const [month, setMonth] = useState(monthNow)
  const [offset, setOffset] = useState(0)
  const report = useQuery({
    queryKey: ['corporate-report', user, path, month, offset],
    enabled: !!month,
    queryFn: ({ signal }) => get<Report[]>(`${path}/reports?month=${encodeURIComponent(month)}&offset=${offset}`, signal),
  })
  return <div className="space-y-3">
    <label className="block">Месяц отчёта <input type="month" value={month} onChange={event => {
      setMonth(event.target.value)
      setOffset(0)
    }} /></label>
    {month && <div className="space-x-3">
      <a href={`${path}/reports?month=${encodeURIComponent(month)}&format=csv`}>Скачать CSV</a>
      <a href={`${path}/reports?month=${encodeURIComponent(month)}&format=xlsx`}>Скачать XLSX</a>
    </div>}
    {month && report.isPending && <p role="status">Загружаем отчёт…</p>}
    {report.isError && <p role="alert">{report.error.message} <button type="button" onClick={() => void report.refetch()}>Повторить</button></p>}
    {report.data?.length === 0 && <p>В этом месяце операций нет.</p>}
    {!!report.data?.length && <div className="cabinet-table" tabIndex={0} role="region" aria-label="Расход и экономия по сотрудникам"><table>
      <thead><tr><th scope="col">Сотрудник</th><th scope="col">Операции</th><th scope="col">Расход</th><th scope="col">Экономия</th></tr></thead>
      <tbody>{report.data.map(row => <tr key={row.user_id ?? 'deleted'}>
        <td>{row.user_id === null ? 'Удалённые аккаунты' : `Сотрудник №${row.user_id}`}</td>
        <td>{row.operations}</td><td>{money(row.charged_minor)}</td><td>{money(row.saved_minor)}</td>
      </tr>)}</tbody>
    </table></div>}
    <Pagination previous={offset > 0 ? () => setOffset(offset - 20) : undefined}
      next={report.data?.length === 20 ? () => setOffset(offset + 20) : undefined} />
  </div>
}

export function CompanyKeys({ path, user }: { path: string; user: number }) {
  const client = useQueryClient()
  const [pages, setPages] = useState([0])
  const [scope, setScope] = useState('reports:read')
  const [secret, setSecret] = useState('')
  const before = pages[pages.length - 1]
  const queryKey = ['corporate-keys', user, path]
  const keys = useQuery({
    queryKey: [...queryKey, before],
    queryFn: ({ signal }) => get<Key[]>(`${path}/keys${before ? `?before=${before}` : ''}`, signal),
  })
  const action = useMutation({
    mutationFn: (id: number | null) => id === null
      ? mutate<{ token: string }>(`${path}/keys`, 'POST', { scope })
      : mutate<never>(`${path}/keys/${id}`, 'DELETE'),
    onSuccess: async result => {
      if (result) {
        setSecret(result.token)
        setPages([0])
      }
      await client.invalidateQueries({ queryKey })
    },
  })
  const next = keys.data?.[19]?.id
  return <div className="space-y-3">
    <label className="block">Доступ <select value={scope} disabled={action.isPending} onChange={event => setScope(event.target.value)}>
      <option value="reports:read">Чтение отчётов</option>
      <option value="invoices:read">Чтение счетов</option>
      <option value="webhooks:read">Подписанные события</option>
    </select></label>
    <button type="button" disabled={action.isPending} onClick={() => { setSecret(''); action.mutate(null) }}>Создать ключ</button>
    {secret && <p role="status">Сохраните ключ. Он показан один раз. <code>{secret}</code></p>}
    {keys.isPending && <p role="status">Загружаем ключи…</p>}
    {keys.isError && <p role="alert">{keys.error.message}</p>}
    {action.isError && <p role="alert">{action.error.message}</p>}
    {keys.data?.length === 0 && <p>Ключей пока нет.</p>}
    <ul>{keys.data?.map(key => <li key={key.id} className="space-x-2">
      <span>№{key.id} · {key.scopes.join(', ')} {key.revoked_at && '· Отозван'}</span>
      {!key.revoked_at && <button type="button" disabled={action.isPending} onClick={() => {
        if (window.confirm(`Отозвать ключ №${key.id}?`)) action.mutate(key.id)
      }}>Отозвать ключ</button>}
    </li>)}</ul>
    <Pagination previous={pages.length > 1 ? () => setPages(pages.slice(0, -1)) : undefined}
      next={next ? () => setPages([...pages, next]) : undefined} />
  </div>
}
