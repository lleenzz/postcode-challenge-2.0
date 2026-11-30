import { useEffect, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Building2, CircleDollarSign, Settings2, Sparkles, Users } from 'lucide-react'
import { Link } from 'react-router-dom'
import { selectConsultationCompany } from '../../../components/Consultation/company'
import Button from '../../../components/Button/Button'
import Dropdown from '../../../components/Dropdown/Dropdown'
import Input from '../../../components/Input/Input'
import CabinetSection from '../../shared/CabinetSection/CabinetSection'
import { getCsrf, loadSession } from '../../../api/auth'
import { fetchCompanyTariff } from '../../../api/economy'
import { readJson } from '../../../api/http'
import './Limits.scss'

interface Department { name: string; monthly_minor: number }
interface Employee { user_id: number; department: string; monthly_minor: number }
interface LimitsConfig { monthly_minor: number; version: number; departments: Department[]; employees: Employee[] }
interface Company { id: number; name: string; role: string }
interface Member { id: number; email: string }
interface Usage { budget: { company_remaining_minor: number; department_remaining_minor: number | null; employee_remaining_minor: number | null } }
interface Choice { options: { code: string; name: string; discount_minor: number }[]; selected: string; remaining_minor: number; can_choose: boolean; is_assumption: boolean }
interface ReportRow { saved_minor: number }

const base = '/api/business/companies'
const money = (minor: number) => (minor / 100).toLocaleString('ru-RU', { style: 'currency', currency: 'RUB' })
const toMinor = (value: string) => Math.max(0, Math.round(Number(value || 0) * 100))
const asRubles = (minor: number) => String(minor / 100)
const currentMonth = () => new Date().toLocaleDateString('sv-SE', { timeZone: 'Europe/Moscow', year: 'numeric', month: '2-digit' })

async function get<T>(path: string, signal: AbortSignal): Promise<T> {
  const response = await fetch(path, { signal })
  if (!response.ok) throw new Error('Не удалось загрузить данные компании.')
  return readJson<T>(response)
}

function EmptyState({ text }: { text: string }) { return <p className="business-benefits__notice">{text}</p> }

export default function Limits() {
  const client = useQueryClient()
  const { data: session } = useQuery({ queryKey: ['session'], queryFn: ({ signal }) => loadSession(signal), retry: false })
  const [companyID, setCompanyID] = useState('')
  const [draft, setDraft] = useState<LimitsConfig | null>(null)
  const [departmentName, setDepartmentName] = useState('')
  const [departmentAmount, setDepartmentAmount] = useState('0')
  const [memberID, setMemberID] = useState('')
  const [memberDepartment, setMemberDepartment] = useState('')
  const [memberAmount, setMemberAmount] = useState('0')
  const companies = useQuery({ queryKey: ['business-companies', session?.id], enabled: Boolean(session), queryFn: ({ signal }) => get<Company[]>(base, signal) })
  const available = companies.data?.filter(item => item.role === 'company_admin') ?? []
  const company = available.find(item => String(item.id) === companyID)
  const limits = useQuery({ queryKey: ['business-limits', session?.id, companyID], enabled: Boolean(session && companyID), queryFn: ({ signal }) => get<LimitsConfig>(`${base}/${companyID}/limits`, signal) })
  const usage = useQuery({ queryKey: ['corporate-usage', session?.id, companyID], enabled: Boolean(session && companyID), queryFn: ({ signal }) => get<Usage>(`${base}/${companyID}/usage`, signal) })
  const choice = useQuery({ queryKey: ['corporate-extra-choice', session?.id, companyID], enabled: Boolean(session && companyID), queryFn: ({ signal }) => get<Choice>(`${base}/${companyID}/extra-choice`, signal) })
  const report = useQuery({ queryKey: ['corporate-report-summary', session?.id, companyID], enabled: Boolean(session && companyID), queryFn: ({ signal }) => get<ReportRow[]>(`${base}/${companyID}/reports?month=${currentMonth()}`, signal) })
  const subscription = useQuery({ queryKey: ['business-company-subscription', company?.id], enabled: Boolean(company), queryFn: ({ signal }) => fetchCompanyTariff(company!.id, signal) })
  const members = useQuery({ queryKey: ['business-employees', session?.id, companyID], enabled: Boolean(session && companyID), queryFn: ({ signal }) => get<Member[]>(`${base}/${companyID}/employees`, signal) })
  const save = useMutation({
    mutationFn: async (value: LimitsConfig) => {
      const { token } = await getCsrf()
      const response = await fetch(`${base}/${companyID}/limits`, { method: 'PUT', headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': token }, body: JSON.stringify(value) })
      if (response.status === 409) throw new Error('Лимиты изменились. Загрузите актуальные данные.')
      if (!response.ok) throw new Error('Не удалось сохранить лимиты. Проверьте введённые значения.')
    },
    onSuccess: () => client.invalidateQueries({ queryKey: ['business-limits', session?.id, companyID] }),
  })

  useEffect(() => { if (!companyID && available[0]) setCompanyID(String(available[0].id)) }, [available, companyID])
  useEffect(() => { setDraft(limits.data ?? null) }, [limits.data, companyID])
  function selectCompany(value: string) {
    setCompanyID(value)
    setDraft(null)
    setDepartmentName('')
    setDepartmentAmount('0')
    setMemberID('')
    setMemberDepartment('')
    setMemberAmount('0')
    save.reset()
    if (session) selectConsultationCompany(session.id, available.find(item => String(item.id) === value))
  }
  function addDepartment() {
    const name = departmentName.trim()
    if (!draft || !name) return
    setDraft({ ...draft, departments: [...draft.departments.filter(item => item.name !== name), { name, monthly_minor: toMinor(departmentAmount) }] })
    setDepartmentName(''); setDepartmentAmount('0')
  }
  function addEmployee() {
    const id = Number(memberID)
    if (!draft || !id) return
    setDraft({ ...draft, employees: [...draft.employees.filter(item => item.user_id !== id), { user_id: id, department: memberDepartment, monthly_minor: toMinor(memberAmount) }] })
    setMemberID(''); setMemberDepartment(''); setMemberAmount('0')
  }

  const budget = usage.data?.budget
  const used = draft && budget ? Math.max(0, draft.monthly_minor - budget.company_remaining_minor) : null
  const totalSaved = report.data?.reduce((total, item) => total + item.saved_minor, 0)
  const selectedChoice = choice.data?.options.find(item => item.code === choice.data?.selected)
  return <CabinetSection title="Выгода и кэшбэк" description="Экономия компании и управление корпоративными привилегиями">
    <div className="business-benefits">
      {companies.isPending && <EmptyState text="Загружаем компании…" />}
      {companies.isError && <p className="cabinet-data__error" role="alert">{companies.error.message}</p>}
      {companies.isSuccess && available.length === 0 && (
        <section className="business-benefits__empty">
          <span className="business-benefits__empty-icon"><Building2 size={20} aria-hidden="true" /></span>
          <h2>Нет доступных компаний</h2>
          <p>Создайте компанию или получите роль администратора, чтобы настраивать корпоративные привилегии и лимиты.</p>
          <Link to="/business/company" className="btn btn-blue sm">Создать компанию</Link>
        </section>
      )}
      {available.length > 0 && <div className="business-benefits__selector"><span>Компания</span><Dropdown options={available.map(item => ({ value: String(item.id), label: item.name }))} value={companyID} onChange={selectCompany} /></div>}
      {company && <>
        {subscription.isSuccess && !subscription.data && <p className="business-benefits__notice">Для использования корпоративных привилегий подключите подписку. <Link to="/business/subscription">Перейти к тарифу</Link></p>}
        {limits.isPending && <EmptyState text="Загружаем лимиты и привилегии…" />}
        {limits.isError && <p className="cabinet-data__error" role="alert">{limits.error.message}</p>}
        {draft && <>
          <div className="business-benefits__metrics" aria-label="Показатели выгоды"><article className="business-benefits__metric"><CircleDollarSign aria-hidden="true" /><span>Экономия по отчёту за месяц</span><strong>{totalSaved === undefined ? '—' : money(totalSaved)}</strong></article><article className="business-benefits__metric"><CircleDollarSign aria-hidden="true" /><span>Использовано бюджета</span><strong>{used === null ? '—' : money(used)}</strong></article><article className="business-benefits__metric"><Building2 aria-hidden="true" /><span>Остаток бюджета компании</span><strong>{budget ? money(budget.company_remaining_minor) : '—'}</strong></article><article className="business-benefits__metric"><Sparkles aria-hidden="true" /><span>Остаток скидки</span><strong>{choice.data ? money(choice.data.remaining_minor) : '—'}</strong></article></div>
          {(usage.isError || choice.isError) && <p className="cabinet-data__error" role="alert">Не удалось загрузить часть данных о привилегиях.</p>}
          <section className="business-benefits__card"><div className="business-benefits__card-head"><span><Sparkles aria-hidden="true" /></span><div><h2>Категория выгоды</h2><p>Общая категория скидки компании на текущий месяц.</p></div></div><p className="business-benefits__value">{selectedChoice ? `${selectedChoice.name} · ${money(selectedChoice.discount_minor)} за единицу` : 'Категория пока не выбрана.'}</p>{choice.data && <div className="business-benefits__chips">{choice.data.options.map(item => <span key={item.code}>{item.name} · {money(item.discount_minor)} за единицу</span>)}</div>}{choice.data && !choice.data.can_choose && <p className="business-benefits__hint">Категория зафиксирована до конца месяца после первого использования.</p>}</section>
          <section className="business-benefits__card"><div className="business-benefits__card-head"><span><Settings2 aria-hidden="true" /></span><div><h2>Корпоративные лимиты</h2><p>Настройте месячный пул, лимиты отделов и сотрудников.</p></div></div><div className="business-benefits__form business-benefits__form--pool"><Input label="Общий месячный пул, ₽" type="number" min="0" max="1000000" step="0.01" value={asRubles(draft.monthly_minor)} onChange={event => setDraft({ ...draft, monthly_minor: toMinor(event.target.value) })} /></div><div className="business-benefits__form"><Input label="Название отдела" value={departmentName} maxLength={80} onChange={event => setDepartmentName(event.target.value)} /><Input label="Лимит отдела, ₽" type="number" min="0" max="1000000" step="0.01" value={departmentAmount} onChange={event => setDepartmentAmount(event.target.value)} /><div className="business-benefits__form-action"><Button text="Добавить отдел" variant="btn-outline" size="sm" onClick={addDepartment} disabled={!departmentName.trim()} /></div></div>{draft.departments.length === 0 ? <EmptyState text="Лимиты отделов пока не добавлены." /> : <div className="business-benefits__chips">{draft.departments.map(item => <span key={item.name}>{item.name} · {money(item.monthly_minor)}<button type="button" aria-label={`Удалить отдел ${item.name}`} onClick={() => setDraft({ ...draft, departments: draft.departments.filter(department => department.name !== item.name), employees: draft.employees.map(member => member.department === item.name ? { ...member, department: '' } : member) })}>×</button></span>)}</div>}</section>
          <section className="business-benefits__card"><div className="business-benefits__card-head"><span><Users aria-hidden="true" /></span><div><h2>Индивидуальные лимиты</h2><p>Назначьте сотрудникам отдельные месячные лимиты.</p></div></div><div className="business-benefits__form business-benefits__form--employee"><div><span className="business-benefits__label">Сотрудник</span><Dropdown options={(members.data ?? []).map(item => ({ value: String(item.id), label: item.email }))} value={memberID} placeholder="Выберите сотрудника" onChange={setMemberID} /></div><div><span className="business-benefits__label">Отдел</span><Dropdown options={[{ value: '', label: 'Без отдела' }, ...draft.departments.map(item => ({ value: item.name, label: item.name }))]} value={memberDepartment} onChange={setMemberDepartment} /></div><Input label="Лимит сотрудника, ₽" type="number" min="0" max="1000000" step="0.01" value={memberAmount} onChange={event => setMemberAmount(event.target.value)} /><div className="business-benefits__form-action"><Button text="Добавить лимит" variant="btn-outline" size="sm" onClick={addEmployee} disabled={!memberID} /></div></div>{members.isError && <p className="cabinet-data__error" role="alert">{members.error.message}</p>}{draft.employees.length === 0 ? <EmptyState text="Индивидуальные лимиты пока не настроены." /> : <div className="business-benefits__chips">{draft.employees.map(item => <span key={item.user_id}>{members.data?.find(member => member.id === item.user_id)?.email ?? `Сотрудник №${item.user_id}`} · {money(item.monthly_minor)}<button type="button" aria-label={`Удалить лимит сотрудника ${item.user_id}`} onClick={() => setDraft({ ...draft, employees: draft.employees.filter(employee => employee.user_id !== item.user_id) })}>×</button></span>)}</div>}<div className="business-benefits__save"><Button text="Сохранить лимиты" loading={save.isPending} onClick={() => save.mutate(draft)} />{save.isError && <p className="cabinet-data__error" role="alert">{save.error.message}</p>}</div></section>
        </>}
      </>}
    </div>
  </CabinetSection>
}
