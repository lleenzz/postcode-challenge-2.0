import { selectConsultationCompany } from '../../../components/Consultation/company'
import { useState, type FormEvent } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { getCsrf, loadSession } from '../../../api/auth'
import { readJson } from '../../../api/http'
import './Employees.scss'

const roles = {
  company_admin: 'Администратор',
  company_accountant: 'Бухгалтер',
  company_user: 'Сотрудник',
}
type Role = keyof typeof roles
interface Member { id: number; email: string; role: Role }
interface Company { id: number; name: string; role: Role }
const base = '/api/business/companies'

async function change<T>(path: string, method: string, body?: object): Promise<T | undefined> {
  const { token } = await getCsrf()
  const response = await fetch(base + path, {
    method,
    headers: { 'X-CSRF-Token': token, ...(body && { 'Content-Type': 'application/json' }) },
    body: body && JSON.stringify(body),
  })
  if (!response.ok) throw new Error('Операция не выполнена. Проверьте данные и права доступа.')
  if (response.status !== 204) return readJson<T>(response)
}

function RoleOptions() {
  return Object.entries(roles).map(([role, label]) => <option key={role} value={role}>{label}</option>)
}

export default function Employees() {
  const { data: session } = useQuery({
    queryKey: ['session'],
    queryFn: ({ signal }) => loadSession(signal),
    retry: false,
  })
  const client = useQueryClient()
  const [company, setCompanyID] = useState('')
  const [companyPages, setCompanyPages] = useState([0])
  const companyAfter = companyPages[companyPages.length - 1]
  const [pages, setPages] = useState([0])
  const [invitation, setInvitation] = useState('')
  const after = pages[pages.length - 1]
  const companies = useQuery({
    queryKey: ['business-companies', session?.id, companyAfter],
    queryFn: async ({ signal }) => {
      const response = await fetch(`${base}?after=${companyAfter}`, { signal })
      if (!response.ok) throw new Error('Не удалось загрузить компании.')
      return readJson<Company[]>(response)
    },
  })
  function setCompany(value: string) {
    setCompanyID(value)
    if (session) selectConsultationCompany(session.id, companies.data?.find(item => String(item.id) === value))
  }
  const employees = useQuery({
    queryKey: ['business-employees', session?.id, company, after],
    enabled: company !== '',
    queryFn: async ({ signal }) => {
      const response = await fetch(`${base}/${company}/employees?after=${after || ''}`, { signal })
      if (!response.ok) throw new Error('Не удалось загрузить сотрудников.')
      return readJson<Member[]>(response)
    },
  })
  const mutation = useMutation({
    mutationFn: ({ path, method, body }: { path: string; method: string; body?: object }) =>
      change<{ token: string }>(path, method, body),
    onSuccess: async result => {
      if (result) setInvitation(result.token)
      await Promise.all([
        client.invalidateQueries({ queryKey: ['business-employees', session?.id] }),
        client.invalidateQueries({ queryKey: ['business-companies', session?.id] }),
      ])
    },
  })

  function invite(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setInvitation('')
    const fields = new FormData(event.currentTarget)
    mutation.mutate({ path: `/${company}/invites`, method: 'POST', body: { email: fields.get('email'), role: fields.get('role') } })
  }

  function accept(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const fields = new FormData(event.currentTarget)
    const id = encodeURIComponent(String(fields.get('company')))
    mutation.mutate({ path: `/${id}/invites/accept`, method: 'POST', body: { token: fields.get('token') } })
  }

  const nextCompany = companies.data?.[19]?.id
  const nextEmployee = employees.data?.[19]?.id

  return (
    <section className="cabinet-workspace space-y-4">
      <h1>Сотрудники</h1>
      <h2>Принять приглашение</h2>
      <form onSubmit={accept} className="space-y-2">
        <label className="block">Номер компании <input name="company" inputMode="numeric" pattern="[1-9][0-9]*" required /></label>
        <label className="block">Код приглашения <input name="token" maxLength={128} required /></label>
        <button disabled={mutation.isPending}>Принять приглашение</button>
      </form>
      {companies.isPending && <p role="status">Загружаем компании…</p>}
      {companies.isError && <p role="alert">{companies.error.message}</p>}
      <label className="block">Компания <select value={company} disabled={mutation.isPending} onChange={event => {
        setCompany(event.target.value)
        setPages([0])
        setInvitation('')
      }}>
        <option value="">Выберите компанию</option>
        {companies.data?.filter(item => item.role === 'company_admin').map(item => <option key={item.id} value={item.id}>{item.name}</option>)}
      </select></label>
      {companyPages.length > 1 && <button type="button" onClick={() => {
        setCompany('')
        setCompanyPages(companyPages.slice(0, -1))
      }}>Предыдущие компании</button>}
      {nextCompany && <button type="button" onClick={() => {
        setCompany('')
        setCompanyPages([...companyPages, nextCompany])
      }}>Следующие компании</button>}
      {company && <>
        <h2>Пригласить сотрудника</h2>
        <form onSubmit={invite} className="space-y-2">
          <label className="block">Электронная почта <input required type="email" name="email" maxLength={254} /></label>
          <label className="block">Роль <select name="role" defaultValue="company_user"><RoleOptions /></select></label>
          <button disabled={mutation.isPending}>Создать приглашение</button>
        </form>
        {invitation && <p role="status">Передайте сотруднику номер компании {company} и код <code>{invitation}</code>. Код действует семь дней.</p>}
        {employees.isPending && <p role="status">Загружаем сотрудников…</p>}
        {employees.isError && <p role="alert">{employees.error.message}</p>}
        {employees.data?.length === 0 && <p>На этой странице нет сотрудников.</p>}
        <ul>
          {employees.data?.map(member => <li key={member.id} className="space-x-2">
            <span>{member.email}</span>
            {member.id === session?.id ? <span>{roles[member.role]}</span> : <>
              <select aria-label={`Роль сотрудника ${member.email}`} value={member.role} disabled={mutation.isPending} onChange={event =>
                mutation.mutate({ path: `/${company}/employees/${member.id}`, method: 'PATCH', body: { role: event.target.value } })
              }><RoleOptions /></select>
              <button type="button" disabled={mutation.isPending} onClick={() => {
                if (window.confirm(`Отключить сотрудника ${member.email}?`)) {
                  mutation.mutate({ path: `/${company}/employees/${member.id}`, method: 'DELETE' })
                }
              }}>Отключить</button>
            </>}
          </li>)}
        </ul>
        {pages.length > 1 && <button type="button" onClick={() => setPages(pages.slice(0, -1))}>Предыдущие сотрудники</button>}
        {nextEmployee && <button type="button" onClick={() => setPages([...pages, nextEmployee])}>Следующие сотрудники</button>}
      </>}
      {mutation.isError && <p role="alert">{mutation.error.message}</p>}
      {mutation.isSuccess && !invitation && <p role="status">Изменения сохранены.</p>}
    </section>
  )
}
