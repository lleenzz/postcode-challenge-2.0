import { selectConsultationCompany } from '../../../components/Consultation/company'
import { useState, type FormEvent } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { getCsrf, loadSession } from '../../../api/auth'
import { readJson } from '../../../api/http'
import './Limits.scss'

interface Department { name: string; monthly_minor: number }
interface Employee { user_id: number; department: string; monthly_minor: number }
interface LimitsConfig {
  monthly_minor: number
  version: number
  departments: Department[]
  employees: Employee[]
}
interface Company { id: number; name: string; role: string }
interface Member { id: number; email: string }
const base = '/api/business/companies'
const asRubles = (minor: number) => (minor / 100).toFixed(2)
const toMinor = (value: FormDataEntryValue | null) => Math.round(Number(value) * 100)

async function get<T>(path: string, signal: AbortSignal): Promise<T> {
  const response = await fetch(path, { signal })
  if (!response.ok) throw new Error('Не удалось загрузить данные.')
  return readJson<T>(response)
}

function BudgetField({ name, initial = 0 }: { name: string; initial?: number }) {
  return <input type="number" name={name} min="0" max="1000000" step="0.01" defaultValue={asRubles(initial)} required />
}

function LimitEditor({ company, sessionID, initial }: { company: string; sessionID: number; initial: LimitsConfig }) {
  const client = useQueryClient()
  const [draft, setDraft] = useState(initial)
  const [after, setAfter] = useState(0)
  const members = useQuery({
    queryKey: ['business-employees', sessionID, company, after],
    queryFn: ({ signal }) => get<Member[]>(`${base}/${company}/employees${after ? `?after=${after}` : ''}`, signal),
  })
  const nextMember = members.data?.[19]?.id
  const save = useMutation({
    mutationFn: async (limits: LimitsConfig) => {
      const { token } = await getCsrf()
      const response = await fetch(`${base}/${company}/limits`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': token },
        body: JSON.stringify(limits),
      })
      if (response.status === 409) throw new Error('Лимиты изменились. Загрузите актуальную версию.')
      if (!response.ok) throw new Error('Не удалось сохранить. Проверьте лимиты, названия отделов и состав сотрудников.')
    },
    onSuccess: () => client.invalidateQueries({ queryKey: ['business-limits', sessionID, company] }),
  })
  function addDepartment(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const fields = new FormData(event.currentTarget)
    const name = String(fields.get('department')).trim()
    if (!name) return
    const department = { name, monthly_minor: toMinor(fields.get('amount')) }
    setDraft({ ...draft, departments: [...draft.departments.filter(item => item.name !== name), department] })
  }

  function addEmployee(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const fields = new FormData(event.currentTarget)
    const id = Number(fields.get('member'))
    const employee = { user_id: id, department: String(fields.get('department')), monthly_minor: toMinor(fields.get('amount')) }
    setDraft({ ...draft, employees: [...draft.employees.filter(item => item.user_id !== id), employee] })
  }

  return (
    <div className="space-y-4">
      <label className="block">Общий месячный пул, ₽ <input type="number" min="0" max="1000000" step="0.01"
        value={draft.monthly_minor / 100} onChange={event => setDraft({ ...draft, monthly_minor: toMinor(event.target.value) })} /></label>
      <h2>Отделы</h2>
      <form onSubmit={addDepartment} className="space-y-2">
        <label className="block">Название отдела <input name="department" required maxLength={80} /></label>
        <label className="block">Лимит отдела, ₽ <BudgetField name="amount" /></label>
        <button>Добавить или обновить отдел</button>
      </form>
      {draft.departments.length === 0 && <p>Отделы пока не добавлены.</p>}
      <ul>
        {draft.departments.map(item => <li key={item.name}>
          {item.name} · {asRubles(item.monthly_minor)} ₽
          <button type="button" className="ml-2" onClick={() => setDraft({
            ...draft,
            departments: draft.departments.filter(dept => dept.name !== item.name),
            employees: draft.employees.map(member => member.department === item.name ? { ...member, department: '' } : member),
          })}>Убрать отдел</button>
        </li>)}
      </ul>
      <h2>Сотрудники</h2>
      {members.isPending && <p role="status">Загружаем сотрудников…</p>}
      {members.isError && <p role="alert">{members.error.message}</p>}
      <form onSubmit={addEmployee} className="space-y-2">
        <label className="block">Сотрудник <select name="member" required defaultValue="">
          <option value="">Выберите сотрудника</option>
          {members.data?.map(member => <option value={member.id} key={member.id}>{member.email}</option>)}
        </select></label>
        <label className="block">Отдел <select name="department">
          <option value="">Без отдела</option>
          {draft.departments.map(dept => <option key={dept.name}>{dept.name}</option>)}
        </select></label>
        <label className="block">Лимит сотрудника, ₽ <BudgetField name="amount" /></label>
        <button>Добавить или обновить лимит</button>
      </form>
      {after > 0 && <button type="button" onClick={() => setAfter(0)}>К началу списка</button>}
      {nextMember && <button type="button" onClick={() => setAfter(nextMember)}>Следующие сотрудники</button>}
      {draft.employees.length === 0 && <p>Индивидуальные лимиты пока не настроены.</p>}
      <ul>
        {draft.employees.map(member => <li key={member.user_id}>
          {members.data?.find(item => item.id === member.user_id)?.email ?? `Сотрудник №${member.user_id}`}
          {' · '}{member.department || 'Без отдела'} · {asRubles(member.monthly_minor)} ₽
          <button type="button" className="ml-2" onClick={() => setDraft({
            ...draft, employees: draft.employees.filter(item => item.user_id !== member.user_id),
          })}>Убрать лимит</button>
        </li>)}
      </ul>
      <button type="button" disabled={save.isPending} onClick={() => save.mutate(draft)}>Сохранить лимиты</button>
      {save.isError && <>
        <p role="alert">{save.error.message}</p>
        <button type="button" onClick={() => client.invalidateQueries({ queryKey: ['business-limits', sessionID, company] })}>Загрузить актуальные лимиты</button>
      </>}
    </div>
  )
}

export default function Limits() {
  const { data: session } = useQuery({
    queryKey: ['session'], queryFn: ({ signal }) => loadSession(signal), retry: false,
  })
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
  const nextCompany = companies.data?.[19]?.id
  const limits = useQuery({
    queryKey: ['business-limits', session?.id, company],
    enabled: !!session && company !== '',
    queryFn: ({ signal }) => get<LimitsConfig>(`${base}/${company}/limits`, signal),
  })
  return (
    <section className="cabinet-workspace space-y-4">
      <h1>Лимиты компании</h1>
      {companies.isPending && <p role="status">Загружаем компании…</p>}
      {companies.isError && <p role="alert">{companies.error.message}</p>}
      <label className="block">Компания <select value={company} onChange={event => setCompany(event.target.value)}>
        <option value="">Выберите компанию</option>
        {companies.data?.filter(item => item.role === 'company_admin').map(item => <option key={item.id} value={item.id}>{item.name}</option>)}
      </select></label>
      {after > 0 && <button type="button" onClick={() => { setCompany(''); setAfter(0) }}>К началу списка</button>}
      {nextCompany && <button type="button" onClick={() => { setCompany(''); setAfter(nextCompany) }}>Следующие компании</button>}
      {company && limits.isPending && <p role="status">Загружаем лимиты…</p>}
      {limits.isError && <p role="alert">{limits.error.message} <button type="button" onClick={() => void limits.refetch()}>Повторить</button></p>}
      {session && limits.data && <LimitEditor key={`${company}:${limits.data.version}`} company={company} sessionID={session.id} initial={limits.data} />}
    </section>
  )
}
