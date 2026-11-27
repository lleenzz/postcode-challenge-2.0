import { useEffect, useState, type FormEvent } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ChevronLeft, ChevronRight, Mail, Plus, Trash2, Users } from 'lucide-react'
import { selectConsultationCompany } from '../../../components/Consultation/company'
import { getCsrf, loadSession } from '../../../api/auth'
import { readJson } from '../../../api/http'
import Button from '../../../components/Button/Button'
import Dropdown from '../../../components/Dropdown/Dropdown'
import Input from '../../../components/Input/Input'
import Modal from '../../../components/Modal/Modal'
import CabinetSection from '../../shared/CabinetSection/CabinetSection'
import './Employees.scss'

const roles = { company_admin: 'Администратор', company_accountant: 'Бухгалтер', company_user: 'Сотрудник' } as const
type Role = keyof typeof roles
interface Member { id: number; email: string; role: Role }
interface Company { id: number; name: string; role: Role; required_seats?: number }
const base = '/api/business/companies'

async function change<T>(path: string, method: string, body?: object): Promise<T | undefined> {
  const { token } = await getCsrf()
  const response = await fetch(base + path, { method, headers: { 'X-CSRF-Token': token, ...(body && { 'Content-Type': 'application/json' }) }, body: body && JSON.stringify(body) })
  if (!response.ok) throw new Error('Операция не выполнена. Проверьте данные и права доступа.')
  if (response.status !== 204) return readJson<T>(response)
}

const roleOptions = Object.entries(roles).map(([value, label]) => ({ value, label }))
const inviteRoleOptions = [
  { value: 'company_user', label: roles.company_user },
  { value: 'company_accountant', label: roles.company_accountant },
]

export default function Employees() {
  const { data: session } = useQuery({ queryKey: ['session'], queryFn: ({ signal }) => loadSession(signal), retry: false })
  const client = useQueryClient()
  const [companyID, setCompanyID] = useState('')
  const [companyPages, setCompanyPages] = useState([0])
  const [pages, setPages] = useState([0])
  const [invitation, setInvitation] = useState('')
  const [inviteEmail, setInviteEmail] = useState('')
  const [inviteRole, setInviteRole] = useState<Role>('company_user')
  const [acceptCompany, setAcceptCompany] = useState('')
  const [acceptToken, setAcceptToken] = useState('')
  const [acceptOpen, setAcceptOpen] = useState(false)
  const [memberToRemove, setMemberToRemove] = useState<Member | null>(null)
  const companyAfter = companyPages[companyPages.length - 1]
  const after = pages[pages.length - 1]
  const companies = useQuery({
    queryKey: ['business-companies', session?.id, companyAfter],
    enabled: Boolean(session),
    queryFn: async ({ signal }) => {
      const response = await fetch(`${base}?after=${companyAfter}`, { signal })
      if (!response.ok) throw new Error('Не удалось загрузить компании.')
      return readJson<Company[]>(response)
    },
  })
  const adminCompanies = (companies.data ?? []).filter(company => company.role === 'company_admin')
  const company = adminCompanies.find(item => String(item.id) === companyID) ?? adminCompanies[0]
  useEffect(() => { if (!companyID && company) setCompanyID(String(company.id)) }, [companyID, company])
  const employees = useQuery({
    queryKey: ['business-employees', session?.id, company?.id, after],
    enabled: Boolean(company),
    queryFn: async ({ signal }) => {
      const response = await fetch(`${base}/${company!.id}/employees?after=${after || ''}`, { signal })
      if (!response.ok) throw new Error('Не удалось загрузить сотрудников.')
      return readJson<Member[]>(response)
    },
  })
  const mutation = useMutation({
    mutationFn: ({ path, method, body }: { path: string; method: string; body?: object }) => change<{ token: string }>(path, method, body),
    onSuccess: async result => {
      if (result) setInvitation(result.token)
      await Promise.all([client.invalidateQueries({ queryKey: ['business-employees', session?.id] }), client.invalidateQueries({ queryKey: ['business-companies', session?.id] })])
    },
  })
  const selectCompany = (value: string) => {
    setCompanyID(value); setPages([0]); setInvitation('')
    if (session) selectConsultationCompany(session.id, adminCompanies.find(item => String(item.id) === value))
  }
  function invite(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!company) return
    setInvitation('')
    mutation.mutate({ path: `/${company.id}/invites`, method: 'POST', body: { email: inviteEmail, role: inviteRole } })
  }
  function accept(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    mutation.mutate({ path: `/${encodeURIComponent(acceptCompany)}/invites/accept`, method: 'POST', body: { token: acceptToken } }, {
      onSuccess: () => { setAcceptOpen(false); setAcceptCompany(''); setAcceptToken('') },
    })
  }
  const nextCompany = companies.data?.[19]?.id
  const nextEmployee = employees.data?.[19]?.id
  return <CabinetSection title="Сотрудники" description="Управление сотрудниками и доступом к корпоративной подписке">
    <div className="employees-page">
      {companies.isSuccess && adminCompanies.length === 0 && <section className="employees-page__accept" aria-labelledby="accept-invite-title"><div><span className="employees-page__accept-title"><Mail size={17} aria-hidden="true" /> Получили приглашение?</span><p id="accept-invite-title">Войдите или зарегистрируйтесь с адресом, на который пришло приглашение, затем укажите его данные.</p></div><Button text="Принять приглашение" variant="btn-outline" size="sm" onClick={() => { mutation.reset(); setAcceptOpen(true) }} /></section>}

      {companies.isPending && <p className="employees-page__loading" role="status">Загружаем компании…</p>}
      {companies.isError && <p className="cabinet-data__error" role="alert">{companies.error.message}</p>}
      {companies.isSuccess && adminCompanies.length === 0 && <section className="employees-page__empty"><span className="employees-page__icon"><Users size={19} aria-hidden="true" /></span><h2>Нет доступных компаний для управления</h2><p>Создайте компанию или получите роль администратора, чтобы приглашать сотрудников.</p></section>}

      {company && <>
        <section className="employees-page__card" aria-labelledby="invite-title"><div className="employees-page__invite-head"><div className="employees-page__card-head"><span className="employees-page__icon"><Plus size={19} aria-hidden="true" /></span><div><h2 id="invite-title">Пригласить сотрудника</h2><p>Приглашение действует семь дней и привязано к указанному адресу электронной почты.</p></div></div>{adminCompanies.length > 1 && <div className="employees-page__selector"><span>Компания</span><Dropdown options={adminCompanies.map(item => ({ value: String(item.id), label: item.name }))} value={String(company.id)} onChange={selectCompany} /></div>}</div><form className="employees-page__invite-form" onSubmit={invite}><Input label="Электронная почта" type="email" value={inviteEmail} onChange={event => setInviteEmail(event.target.value)} autoComplete="email" maxLength={254} required /><div className="employees-page__role-field"><span>Роль</span><Dropdown options={inviteRoleOptions} value={inviteRole} onChange={value => setInviteRole(value as Role)} disabled={mutation.isPending} /></div><div className="employees-page__invite-action"><Button text="Пригласить сотрудника" type="submit" icon={<Plus size={16} aria-hidden="true" />} loading={mutation.isPending} /></div></form>{invitation && <p className="employees-page__invitation" role="status">Передайте сотруднику номер организации <strong>{company.id}</strong> и код <code>{invitation}</code>. Для принятия приглашения он должен войти в аккаунт с указанным email.</p>}</section>

        <section className="employees-page__card employees-page__table-card" aria-labelledby="employees-table-title"><div className="employees-page__table-head"><div><h2 id="employees-table-title">Список сотрудников</h2><p>Управляйте ролями и доступом пользователей компании.</p></div></div>{employees.isPending && <p className="employees-page__loading" role="status">Загружаем сотрудников…</p>}{employees.isError && <p className="cabinet-data__error" role="alert">{employees.error.message}</p>}{employees.data?.length === 0 && <p className="employees-page__empty-list">В этой компании пока нет сотрудников.</p>}{employees.data && employees.data.length > 0 && <div className="employees-page__table-wrap"><table><thead><tr><th>Электронная почта</th><th>Роль</th><th><span className="employees-page__actions-label">Действия</span></th></tr></thead><tbody>{employees.data.map(member => <tr key={member.id}><td data-label="Электронная почта">{member.email}</td><td data-label="Роль">{member.id === session?.id ? <span className="employees-page__role">{roles[member.role]}</span> : <Dropdown options={roleOptions} value={member.role} disabled={mutation.isPending} onChange={value => mutation.mutate({ path: `/${company.id}/employees/${member.id}`, method: 'PATCH', body: { role: value } })} />}</td><td data-label="Действия">{member.id !== session?.id && <Button text="Отключить" variant="btn-danger-outline" size="sm" icon={<Trash2 size={15} aria-hidden="true" />} disabled={mutation.isPending} onClick={() => { mutation.reset(); setMemberToRemove(member) }} />}</td></tr>)}</tbody></table></div>}<div className="employees-page__pagination">{pages.length > 1 && <Button text="Предыдущие сотрудники" variant="btn-outline" size="sm" icon={<ChevronLeft size={16} aria-hidden="true" />} onClick={() => setPages(pages.slice(0, -1))} />}{nextEmployee && <Button text="Следующие сотрудники" variant="btn-outline" size="sm" icon={<ChevronRight size={16} aria-hidden="true" />} onClick={() => setPages([...pages, nextEmployee])} />}</div></section>
      </>}
      <div className="employees-page__pagination">{companyPages.length > 1 && <Button text="Предыдущие компании" variant="btn-outline" size="sm" icon={<ChevronLeft size={16} aria-hidden="true" />} onClick={() => { setCompanyID(''); setCompanyPages(companyPages.slice(0, -1)) }} />}{nextCompany && <Button text="Следующие компании" variant="btn-outline" size="sm" icon={<ChevronRight size={16} aria-hidden="true" />} onClick={() => { setCompanyID(''); setCompanyPages([...companyPages, nextCompany]) }} />}</div>
      {mutation.isError && <p className="cabinet-data__error" role="alert">{mutation.error.message}</p>}
      {mutation.isSuccess && !invitation && <p className="employees-page__success" role="status">Изменения сохранены.</p>}
      <Modal isOpen={acceptOpen} onClose={() => setAcceptOpen(false)} title="Принять приглашение"><form className="employees-page__accept-form" onSubmit={accept}><p>Укажите номер организации и код из приглашения. Они доступны только у администратора компании.</p><Input label="Номер организации" value={acceptCompany} onChange={event => setAcceptCompany(event.target.value)} inputMode="numeric" pattern="[1-9][0-9]*" required /><Input label="Код приглашения" value={acceptToken} onChange={event => setAcceptToken(event.target.value)} maxLength={128} required /><div className="employees-page__modal-actions"><Button text="Принять приглашение" type="submit" loading={mutation.isPending} /><Button text="Отмена" type="button" variant="btn-outline" disabled={mutation.isPending} onClick={() => setAcceptOpen(false)} /></div></form></Modal>
      <Modal isOpen={Boolean(memberToRemove)} onClose={() => setMemberToRemove(null)} title="Отключить сотрудника"><div className="employees-page__modal"><p>Сотрудник {memberToRemove?.email} потеряет доступ к корпоративному кабинету.</p><div><Button text="Отключить" variant="btn-danger-outline" loading={mutation.isPending} onClick={() => { if (memberToRemove && company) mutation.mutate({ path: `/${company.id}/employees/${memberToRemove.id}`, method: 'DELETE' }, { onSuccess: () => setMemberToRemove(null) }) }} /><Button text="Отмена" variant="btn-outline" disabled={mutation.isPending} onClick={() => setMemberToRemove(null)} /></div></div></Modal>
    </div>
  </CabinetSection>
}
