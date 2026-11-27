import { useEffect, useState, type FormEvent } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Building2, ChevronLeft, ChevronRight, FileText, Plus } from 'lucide-react'
import { AuthError, getCsrf, loadSession } from '../../../api/auth'
import { readJson } from '../../../api/http'
import Button from '../../../components/Button/Button'
import Dropdown from '../../../components/Dropdown/Dropdown'
import Input from '../../../components/Input/Input'
import CabinetSection from '../../shared/CabinetSection/CabinetSection'
import './Company.scss'

interface Registration { name: string; inn: string; kpp: string }
interface CompanyDetails extends Registration { id: number; role: 'company_admin' | 'company_user' | 'company_accountant'; required_seats?: number }

const url = '/api/business/companies'
const pageSize = 20
const roleLabel = { company_admin: 'Администратор', company_user: 'Сотрудник', company_accountant: 'Бухгалтер' } as const

async function registerCompany(input: Registration): Promise<CompanyDetails> {
  const { token } = await getCsrf()
  const response = await fetch(url, { method: 'POST', headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': token }, body: JSON.stringify(input) })
  if (!response.ok) throw new AuthError(response.status)
  return readJson<CompanyDetails>(response)
}

export default function Company() {
  const client = useQueryClient()
  const { data: session } = useQuery({ queryKey: ['session'], queryFn: ({ signal }) => loadSession(signal), retry: false })
  const [cursors, setCursors] = useState([0])
  const [selectedID, setSelectedID] = useState('')
  const [name, setName] = useState('')
  const [inn, setInn] = useState('')
  const [kpp, setKpp] = useState('')
  const after = cursors[cursors.length - 1]
  const companies = useQuery({
    queryKey: ['business-companies', session?.id, after],
    enabled: session?.role === 'customer',
    queryFn: async ({ signal }) => {
      const response = await fetch(`${url}?after=${after}`, { signal })
      if (!response.ok) throw new AuthError(response.status)
      return readJson<CompanyDetails[]>(response)
    },
  })
  const selected = companies.data?.find(company => String(company.id) === selectedID) ?? companies.data?.[0]
  useEffect(() => { if (!selectedID && selected) setSelectedID(String(selected.id)) }, [selectedID, selected])
  const registration = useMutation({
    mutationFn: registerCompany,
    onSuccess: async (company) => {
      await client.invalidateQueries({ queryKey: ['business-companies'] })
      setSelectedID(String(company.id)); setName(''); setInn(''); setKpp('')
    },
  })

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    registration.mutate({ name, inn, kpp })
  }
  const error = registration.error
  const errorMessage = error instanceof AuthError && error.status === 409
    ? 'Компания с таким ИНН уже подключена.'
    : error instanceof AuthError && error.status === 400
      ? 'Проверьте ИНН и КПП. Для ИП оставьте КПП пустым.'
      : 'Не удалось подключить компанию. Попробуйте ещё раз.'

  if (session?.role && session.role !== 'customer') return <CabinetSection title="Компания" description="Информация об организации и управление корпоративным профилем"><p className="company-page__notice">Корпоративный кабинет доступен из личного аккаунта.</p></CabinetSection>

  return <CabinetSection title="Компания" description="Информация об организации и управление корпоративным профилем">
    <div className="company-page">
      {companies.isPending && <p className="company-page__loading" role="status">Загружаем организации…</p>}
      {companies.isError && <p className="cabinet-data__error" role="alert">Не удалось загрузить список организаций.</p>}

      {companies.data && companies.data.length > 0 && <>
        {companies.data.length > 1 && <div className="company-page__selector"><span>Организация</span><Dropdown options={companies.data.map(company => ({ value: String(company.id), label: company.name }))} value={String(selected?.id ?? '')} onChange={setSelectedID} /></div>}
        {selected && <div className="company-page__cards">
          <section className="company-page__card" aria-labelledby="company-main-title"><div className="company-page__card-heading"><span className="company-page__icon"><Building2 size={19} aria-hidden="true" /></span><div><h2 id="company-main-title">Основная информация</h2><p>Данные зарегистрированной организации</p></div></div><dl className="company-page__details"><div><dt>Наименование</dt><dd>{selected.name}</dd></div><div><dt>Роль в компании</dt><dd><span className="company-page__role">{roleLabel[selected.role]}</span></dd></div>{selected.required_seats !== undefined && <div><dt>Занимаемые места</dt><dd>{selected.required_seats}</dd></div>}</dl></section>
          <section className="company-page__card" aria-labelledby="company-requisites-title"><div className="company-page__card-heading"><span className="company-page__icon"><FileText size={19} aria-hidden="true" /></span><div><h2 id="company-requisites-title">Реквизиты компании</h2><p>Используются для оформления корпоративного профиля</p></div></div><dl className="company-page__details company-page__details--two"><div><dt>ИНН</dt><dd>{selected.inn || 'Не указан'}</dd></div><div><dt>КПП</dt><dd>{selected.kpp || 'Не указан'}</dd></div></dl></section>
        </div>}
        <div className="company-page__pagination">{cursors.length > 1 && <Button text="Предыдущие организации" variant="btn-outline" size="sm" icon={<ChevronLeft size={16} aria-hidden="true" />} onClick={() => { setSelectedID(''); setCursors(cursors.slice(0, -1)) }} />}{companies.data.length === pageSize && <Button text="Следующие организации" variant="btn-outline" size="sm" icon={<ChevronRight size={16} aria-hidden="true" />} onClick={() => { const last = companies.data?.at(-1); if (last) { setSelectedID(''); setCursors([...cursors, last.id]) } }} />}</div>
      </>}

      {companies.isSuccess && companies.data.length === 0 && <section className="company-page__empty"><span className="company-page__icon"><Building2 size={19} aria-hidden="true" /></span><h2>Организация ещё не зарегистрирована</h2><p>Добавьте юридическое лицо или ИП, чтобы подключить корпоративный тариф и управлять сотрудниками.</p></section>}

      <section className="company-page__card company-page__create" aria-labelledby="company-create-title"><div className="company-page__card-heading"><span className="company-page__icon"><Plus size={19} aria-hidden="true" /></span><div><h2 id="company-create-title">{companies.data?.length ? 'Добавить организацию' : 'Создать компанию'}</h2><p>{companies.data?.length ? 'Подключите ещё одно юридическое лицо или ИП' : 'Добавьте юридическое лицо или ИП в корпоративный кабинет'}</p></div></div><form className="company-page__form" onSubmit={submit}><Input label="Наименование" value={name} onChange={event => setName(event.target.value)} required maxLength={150} autoComplete="organization" /><Input label="ИНН" value={inn} onChange={event => setInn(event.target.value)} required inputMode="numeric" pattern="[0-9]{10}|[0-9]{12}" maxLength={12} /><Input label="КПП (для юрлиц)" value={kpp} onChange={event => setKpp(event.target.value)} inputMode="numeric" pattern="[0-9]{9}" maxLength={9} /><div className="company-page__form-actions"><Button text={companies.data?.length ? 'Добавить организацию' : 'Создать компанию'} type="submit" icon={<Plus size={16} aria-hidden="true" />} loading={registration.isPending} /></div></form>{registration.isError && <p className="cabinet-data__error" role="alert">{errorMessage}</p>}{registration.isSuccess && <p className="company-page__success" role="status">Компания «{registration.data.name}» подключена.</p>}</section>
    </div>
  </CabinetSection>
}
