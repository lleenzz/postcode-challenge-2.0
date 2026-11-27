import { useState, type FormEvent } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { AuthError, getCsrf, loadSession } from '../../../api/auth'
import { readJson } from '../../../api/http'
import './Company.scss'

interface Registration {
  name: string
  inn: string
  kpp: string
}

interface CompanyDetails extends Registration {
  id: number
  role: 'company_admin' | 'company_user' | 'company_accountant'
}

const url = '/api/business/companies'
const pageSize = 20

async function registerCompany(input: Registration): Promise<CompanyDetails> {
  const { token } = await getCsrf()
  const response = await fetch(url, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': token },
    body: JSON.stringify(input),
  })
  if (!response.ok) throw new AuthError(response.status)
  return readJson<CompanyDetails>(response)
}

export default function Company() {
  const client = useQueryClient()
  const { data: session } = useQuery({
    queryKey: ['session'],
    queryFn: ({ signal }) => loadSession(signal),
    retry: false,
  })
  const [cursors, setCursors] = useState([0])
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
  const registration = useMutation({
    mutationFn: registerCompany,
    onSuccess: () => client.invalidateQueries({ queryKey: ['business-companies'] }),
  })

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = new FormData(event.currentTarget)
    registration.mutate({
      name: String(form.get('name')),
      inn: String(form.get('inn')),
      kpp: String(form.get('kpp')),
    })
  }

  const error = registration.error
  const message = error instanceof AuthError && error.status === 409
    ? 'Компания с таким ИНН уже подключена.'
    : error instanceof AuthError && error.status === 400
      ? 'Проверьте ИНН и КПП. Для ИП оставьте КПП пустым.'
      : 'Не удалось подключить компанию. Попробуйте ещё раз.'

  if (session?.role !== 'customer') return <p>Корпоративный кабинет доступен из личного аккаунта.</p>

  return (
    <section className="cabinet-workspace">
      <h1>Компания</h1>
      {companies.isPending && <p role="status">Загружаем список компаний…</p>}
      {companies.isError && <p role="alert">Не удалось загрузить список компаний.</p>}
      {companies.data?.length === 0 && <p>На этой странице нет компаний.</p>}
      <ul>
        {companies.data?.map(company => (
          <li key={company.id}>
            <strong>{company.name}</strong>
            {' · '}{company.role === 'company_admin' ? 'Администратор' : company.role === 'company_accountant' ? 'Бухгалтер' : 'Сотрудник'}
            {company.inn && <> · ИНН {company.inn}{company.kpp && <> · КПП {company.kpp}</>}</>}
          </li>
        ))}
      </ul>
      {cursors.length > 1 && (
        <button type="button" onClick={() => setCursors(cursors.slice(0, -1))}>Назад</button>
      )}
      {companies.data?.length === pageSize && (
        <button type="button" onClick={() => {
          const last = companies.data?.at(-1)
          if (last) setCursors([...cursors, last.id])
        }}>Далее</button>
      )}
      <h2>Подключить юридическое лицо или ИП</h2>
      <form onSubmit={submit} className="space-y-3">
        <label className="block">Наименование <input required name="name" maxLength={150} /></label>
        <label className="block">ИНН <input required name="inn" inputMode="numeric" pattern="[0-9]{10}|[0-9]{12}" maxLength={12} /></label>
        <label className="block">КПП (для юрлиц) <input name="kpp" inputMode="numeric" pattern="[0-9]{9}" maxLength={9} /></label>
        <button type="submit" disabled={registration.isPending}>Подключить компанию</button>
        {registration.isError && <p role="alert">{message}</p>}
        {registration.isSuccess && <p role="status">Компания «{registration.data.name}» подключена.</p>}
      </form>
    </section>
  )
}
