import { useEffect, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { ArrowRight, Building2, Check, CreditCard, FileText, SlidersHorizontal, Users } from 'lucide-react'
import { Link } from 'react-router-dom'
import Dropdown from '../../../components/Dropdown/Dropdown'
import CabinetSection from '../../shared/CabinetSection/CabinetSection'
import { loadSession } from '../../../api/auth'
import { fetchCompanies, fetchCompanyTariff } from '../../../api/economy'
import { readJson } from '../../../api/http'
import { TARIFF_CATALOG, formatRubles } from '../../../data/tariffs'
import './Subscription.scss'

interface Company { id: number; name: string; role: 'company_admin' | 'company_user' | 'company_accountant'; required_seats?: number }
interface Plan { name: string; price_kopecks: number; seats_included: number; extra_seat_price_kopecks: number; is_assumption: boolean }

async function loadPlan(signal: AbortSignal) {
  const response = await fetch('/api/business/plan', { signal })
  if (!response.ok) throw new Error('Не удалось загрузить тариф.')
  return readJson<Plan>(response)
}

export default function Subscription() {
  const { data: session } = useQuery({ queryKey: ['session'], queryFn: ({ signal }) => loadSession(signal), retry: false })
  const [companyID, setCompanyID] = useState('')
  const companies = useQuery({ queryKey: ['business-companies', session?.id, 0], enabled: Boolean(session), queryFn: ({ signal }) => fetchCompanies(0, signal) as Promise<Company[]> })
  const availableCompanies = (companies.data ?? []).filter(company => company.role !== 'company_accountant')
  const company = availableCompanies.find(item => String(item.id) === companyID) ?? availableCompanies[0]
  useEffect(() => { if (!companyID && company) setCompanyID(String(company.id)) }, [companyID, company])
  const plan = useQuery({ queryKey: ['business-plan'], enabled: Boolean(session), queryFn: ({ signal }) => loadPlan(signal) })
  const subscription = useQuery({ queryKey: ['business-company-subscription', company?.id], enabled: Boolean(company), queryFn: ({ signal }) => fetchCompanyTariff(company!.id, signal) })
  const catalog = TARIFF_CATALOG.business
  const occupiedSeats = company?.required_seats ?? null
  const availableSeats = subscription.data && occupiedSeats !== null ? Math.max(0, subscription.data.seats - occupiedSeats) : null

  const features = plan.data ? [
    `${plan.data.seats_included} мест включено`,
    `Дополнительное место — ${formatRubles(plan.data.extra_seat_price_kopecks)} / мес.`,
    ...catalog.landingFeatures,
    catalog.fastTrackSummary,
  ] : []

  return <CabinetSection title="Подписка" description="Корпоративный тариф и управление подпиской">
    <div className="business-subscription">
      {companies.isPending || plan.isPending ? <p className="business-subscription__loading" role="status">Загружаем корпоративный тариф…</p> : null}
      {(companies.isError || plan.isError) && <p className="cabinet-data__error" role="alert">Не удалось загрузить данные тарифа. Обновите страницу и попробуйте ещё раз.</p>}

      {companies.isSuccess && availableCompanies.length === 0 && <section className="business-subscription__empty"><span><Building2 size={16} aria-hidden="true" /> Корпоративный кабинет</span><h2>Сначала создайте компанию</h2><p>Для подключения тарифа «Бизнес» необходимо зарегистрировать юридическое лицо или ИП.</p><Link to="/business/company" className="btn btn-blue sm">Создать компанию</Link></section>}

      {companies.isSuccess && company && <>
        {availableCompanies.length > 1 && <div className="business-subscription__selector"><span>Компания</span><Dropdown options={availableCompanies.map(item => ({ value: String(item.id), label: item.name }))} value={String(company.id)} onChange={setCompanyID} /></div>}
        {subscription.isPending && <p className="business-subscription__loading" role="status">Проверяем текущую подписку…</p>}
        {subscription.isError && <p className="cabinet-data__error" role="alert">Не удалось проверить текущую подписку компании.</p>}
        {plan.data && <article className="business-subscription__plan"><div className="business-subscription__plan-head"><div><div className="business-subscription__plan-badges"><span className="business-subscription__badge">{catalog.badge}</span>{subscription.data && <span className="business-subscription__status">Активна</span>}</div><h2>{plan.data.name}</h2><p>{catalog.overview}</p></div><div className="business-subscription__price"><strong>{formatRubles(plan.data.price_kopecks)}</strong><span>/ мес.</span></div></div><ul>{features.slice(0, 4).map(feature => <li key={feature}><Check size={16} aria-hidden="true" /><span>{feature}</span></li>)}</ul><div className="business-subscription__plan-actions">{subscription.isSuccess && !subscription.data && <Link to={company.role === 'company_admin' ? '/business/subscription/versioned' : '/business/company'} className="btn btn-blue sm">Выбрать тариф</Link>}{subscription.data && <Link to="/business/subscription/versioned" className="btn btn-outline sm">Изменить параметры</Link>}<Link to="/plans/business" className="business-subscription__more">Подробнее <ArrowRight size={15} aria-hidden="true" /></Link></div></article>}

        {subscription.isSuccess && subscription.data && <section className="business-subscription__active" aria-label="Управление активной подпиской"><div className="business-subscription__active-head"><span className="business-subscription__active-icon"><CreditCard size={19} aria-hidden="true" /></span><div><h2>{subscription.data.tariff_name}</h2><p>Доступ действует до {new Date(subscription.data.current_period_end).toLocaleDateString('ru-RU')}.</p></div></div><div className="business-subscription__stats"><div><span>Оплачено мест</span><strong>{subscription.data.seats}</strong></div><div><span>Занято мест</span><strong>{occupiedSeats ?? '—'}</strong></div><div><span>Доступно мест</span><strong>{availableSeats ?? '—'}</strong></div></div><div className="business-subscription__actions"><Link to="/business/employees"><Users size={16} aria-hidden="true" /> Сотрудники</Link><Link to="/business/limits"><SlidersHorizontal size={16} aria-hidden="true" /> Выгода и лимиты</Link><Link to="/business/invoices"><FileText size={16} aria-hidden="true" /> Счета и платежи</Link></div></section>}
      </>}
    </div>
  </CabinetSection>
}
