import { selectConsultationCompany } from '../../components/Consultation/company'
import { useState, type ReactNode } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { getCsrf, loadSession } from '../../api/auth'
import { readJson } from '../../api/http'
import Pagination from '../../components/Pagination/Pagination'
import Button from '../../components/Button/Button'
import Dropdown from '../../components/Dropdown/Dropdown'
import Input from '../../components/Input/Input'
import CabinetSection from '../shared/CabinetSection/CabinetSection'
import './Finance.scss'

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

function FinanceWorkspace({ initialTab }: { initialTab: 'history' | 'payments' }) {
  const { data: session } = useQuery({ queryKey: ['session'], queryFn: ({ signal }) => loadSession(signal), retry: false })
  const [company, setCompany] = useState('')
  const [tab, setTab] = useState(initialTab)
  const companies = useQuery({
    queryKey: ['business-companies', session?.id, 'finance'],
    enabled: Boolean(session),
    queryFn: ({ signal }) => get<Company[]>(base, signal),
  })
  const available = companies.data?.filter(item => item.role === 'company_admin' || item.role === 'company_accountant') ?? []
  const selected = available.find(item => String(item.id) === company)
  const path = selected ? `${base}/${selected.id}` : ''
  const canManage = selected?.role === 'company_admin'

  return <CabinetSection title="История и платежи" description="Операции компании, платежи и финансовые документы">
    <div className="business-finance">
      {companies.isPending && <p className="business-finance__notice" role="status">Загружаем компании…</p>}
      {companies.isError && <p className="cabinet-data__error" role="alert">{companies.error.message}</p>}
      {companies.isSuccess && available.length === 0 && <p className="business-finance__notice">Нет доступных компаний для просмотра операций и документов.</p>}
      {available.length > 0 && <div className="business-finance__selector"><span>Компания</span><Dropdown options={available.map(item => ({ value: String(item.id), label: item.name }))} value={company} placeholder="Выберите компанию" onChange={value => { setCompany(value); if (session) selectConsultationCompany(session.id, available.find(item => String(item.id) === value)) }} /></div>}
      {selected && <>
        <div className="business-finance__tabs" role="tablist" aria-label="Разделы истории и платежей">
          <button type="button" role="tab" aria-selected={tab === 'history'} className={tab === 'history' ? 'is-active' : ''} onClick={() => setTab('history')}>История операций</button>
          <button type="button" role="tab" aria-selected={tab === 'payments'} className={tab === 'payments' ? 'is-active' : ''} onClick={() => setTab('payments')}>Платежи и счета</button>
        </div>
        {tab === 'history' ? <CompanyReport path={path} user={session!.id} /> : <InvoiceList path={path} user={session!.id} canManage={canManage} />}
        <ReportsCard path={path} user={session!.id} />
      </>}
    </div>
  </CabinetSection>
}

export function BusinessFinance({ initialTab }: { initialTab: 'history' | 'payments' }) {
  return <FinanceWorkspace initialTab={initialTab} />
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
  return <section className="business-finance__card" aria-label="Платежи и счета">
    <div className="business-finance__card-head"><div><h2>Платежи и счета</h2><p>Счета компании, статусы оплаты и финансовые документы.</p></div>{canManage && <Button type="button" text="Выставить счёт" variant="btn-outline" size="sm" disabled={action.isPending} onClick={() => action.mutate(null)} />}</div>
    {invoices.isPending && <p className="business-finance__notice" role="status">Загружаем счета…</p>}
    {invoices.isError && <p className="cabinet-data__error" role="alert">{invoices.error.message}</p>}
    {action.isError && <p className="cabinet-data__error" role="alert">{action.error.message}</p>}
    {action.data && <p className="business-finance__success" role="status">Счёт №{action.data.id} {action.data.status === 'paid' ? 'оплачен (имитация)' : 'выставлен'}.</p>}
    {invoices.data?.length === 0 && <p className="business-finance__notice">Счетов пока нет.</p>}
    {!!invoices.data?.length && <div className="business-finance__table" tabIndex={0} role="region" aria-label="Счета компании"><table><thead><tr><th scope="col">Счёт</th><th scope="col">Период</th><th scope="col">Сумма</th><th scope="col">Статус</th><th scope="col">Документы и действия</th></tr></thead><tbody>{invoices.data.map(invoice => <tr key={invoice.id}><td data-label="Счёт">№{invoice.id}</td><td data-label="Период">{invoice.month}</td><td data-label="Сумма">{money(invoice.amount_minor)}</td><td data-label="Статус"><span className={`business-finance__status business-finance__status--${invoice.status}`}>{invoice.status === 'paid' ? 'Оплачен' : 'Выставлен'}</span></td><td data-label="Действия"><div className="business-finance__actions"><a href={`${path}/invoices/${invoice.id}/html`} target="_blank" rel="noreferrer">Счёт</a>{invoice.has_act && <a href={`${path}/invoices/${invoice.id}/act`} target="_blank" rel="noreferrer">Акт</a>}{canManage && invoice.status === 'issued' && <Button type="button" text="Имитировать оплату" variant="btn-outline" size="sm" disabled={action.isPending} onClick={() => action.mutate(invoice.id)} />}</div></td></tr>)}</tbody></table></div>}
    <Pagination previous={pages.length > 1 ? () => setPages(pages.slice(0, -1)) : undefined}
      next={next ? () => setPages([...pages, next]) : undefined} />
  </section>
}

export function CompanyReport({ path, user }: { path: string; user: number }) {
  const [month, setMonth] = useState(monthNow)
  const [offset, setOffset] = useState(0)
  const report = useQuery({
    queryKey: ['corporate-report', user, path, month, offset],
    enabled: !!month,
    queryFn: ({ signal }) => get<Report[]>(`${path}/reports?month=${encodeURIComponent(month)}&offset=${offset}`, signal),
  })
  return <section className="business-finance__card" aria-label="История операций">
    <div className="business-finance__card-head"><div><h2>История операций</h2><p>Операции сотрудников и полученная выгода за выбранный месяц.</p></div><Input label="Месяц" type="month" value={month} onChange={event => {
      setMonth(event.target.value)
      setOffset(0)
    }} /></div>
    {month && report.isPending && <p className="business-finance__notice" role="status">Загружаем историю…</p>}
    {report.isError && <p className="cabinet-data__error" role="alert">{report.error.message} <button type="button" onClick={() => void report.refetch()}>Повторить</button></p>}
    {report.data?.length === 0 && <p className="business-finance__notice">В этом месяце операций нет.</p>}
    {!!report.data?.length && <div className="business-finance__table" tabIndex={0} role="region" aria-label="Расход и экономия по сотрудникам"><table>
      <thead><tr><th scope="col">Сотрудник</th><th scope="col">Операции</th><th scope="col">Расход</th><th scope="col">Экономия</th></tr></thead>
      <tbody>{report.data.map(row => <tr key={row.user_id ?? 'deleted'}>
        <td data-label="Сотрудник">{row.user_id === null ? 'Удалённые аккаунты' : `Сотрудник №${row.user_id}`}</td>
        <td data-label="Операции">{row.operations}</td><td data-label="Расход">{money(row.charged_minor)}</td><td data-label="Экономия">{money(row.saved_minor)}</td>
      </tr>)}</tbody>
    </table></div>}
    <Pagination previous={offset > 0 ? () => setOffset(offset - 20) : undefined}
      next={report.data?.length === 20 ? () => setOffset(offset + 20) : undefined} />
  </section>
}

function ReportsCard({ path, user }: { path: string; user: number }) {
  const [month, setMonth] = useState(monthNow)
  return <section className="business-finance__reports" aria-label="Отчёты и документы"><div><h2>Отчёты и документы</h2><p>Скачайте отчёт по операциям компании за выбранный месяц.</p></div><div className="business-finance__report-actions"><Input label="Период" type="month" value={month} onChange={event => setMonth(event.target.value)} />{month && <div><a href={`${path}/reports?month=${encodeURIComponent(month)}&format=csv`}>Скачать CSV</a><a href={`${path}/reports?month=${encodeURIComponent(month)}&format=xlsx`}>Скачать XLSX</a></div>}</div></section>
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
