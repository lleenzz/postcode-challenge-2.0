import { useEffect, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { ArrowRight, Building2, Check, CreditCard, FileText, SlidersHorizontal, Users } from 'lucide-react'
import { Link } from 'react-router-dom'
import Dropdown from '../../../components/Dropdown/Dropdown'
import CabinetSection from '../../shared/CabinetSection/CabinetSection'
import { loadSession } from '../../../api/auth'
import { fetchCategories, fetchCompanies, fetchCompanyTariff, fetchTariffs } from '../../../api/economy'
import { TARIFF_CATALOG, formatRubles } from '../../../data/tariffs'
import './Subscription.scss'

interface Company { id: number; name: string; role: 'company_admin' | 'company_user' | 'company_accountant'; required_seats?: number }

export default function Subscription() {
  const { data: session } = useQuery({ queryKey: ['session'], queryFn: ({ signal }) => loadSession(signal), retry: false })
  const [companyID, setCompanyID] = useState('')
  const companies = useQuery({ queryKey: ['business-companies', session?.id, 0], enabled: Boolean(session), queryFn: ({ signal }) => fetchCompanies(0, signal) as Promise<Company[]> })
  const availableCompanies = (companies.data ?? []).filter(company => company.role !== 'company_accountant')
  const company = availableCompanies.find(item => String(item.id) === companyID) ?? availableCompanies[0]
  useEffect(() => { if (!companyID && company) setCompanyID(String(company.id)) }, [companyID, company])
  const tariffs = useQuery({ queryKey: ['versioned-tariffs'], enabled: Boolean(session), queryFn: ({ signal }) => fetchTariffs(signal) })
  const categories = useQuery({ queryKey: ['tariff-categories'], enabled: Boolean(session), queryFn: ({ signal }) => fetchCategories(signal) })
  const subscription = useQuery({ queryKey: ['business-company-subscription', company?.id], enabled: Boolean(company), queryFn: ({ signal }) => fetchCompanyTariff(company!.id, signal) })
  const catalog = TARIFF_CATALOG.business
  const apiPlan = tariffs.data?.items.find(item => item.code === 'business')
  const categoryNames = Object.fromEntries((categories.data?.items ?? []).map(item => [item.code, item.name]))
  const occupiedSeats = company?.required_seats ?? null
  const availableSeats = subscription.data && occupiedSeats !== null ? Math.max(0, subscription.data.seats - occupiedSeats) : null

  const priceKopecks = apiPlan?.price_kopecks ?? catalog.defaultPriceKopecks
  const includedSeats = apiPlan?.included_seats ?? catalog.includedSeats
  const extraSeatPrice = apiPlan?.extra_seat_price_kopecks ?? catalog.extraSeatPriceKopecks ?? 20000
  const extraSeatBase = apiPlan?.extra_seat_base_budget_kopecks ?? 11500
  const extraSeatExtra = apiPlan?.extra_seat_extra_budget_kopecks ?? 18500
  const baseBudget = apiPlan?.base_budget_kopecks ?? catalog.baseBudgetKopecks
  const extraBudget = apiPlan?.extra_budget_kopecks ?? catalog.extraBudgetKopecks
  const totalBudget = baseBudget + extraBudget
  const categoryLimit = apiPlan?.category_limit ?? catalog.categoryLimit

  const features = [
    `${includedSeats} рабочих мест включено + бесплатный доступ для бухгалтера`,
    `Дополнительное место — ${formatRubles(extraSeatPrice)} / мес. (+${formatRubles(extraSeatBase)} к базовому лимиту и +${formatRubles(extraSeatExtra)} к лимиту акций)`,
    `Лимит выгоды до ${formatRubles(totalBudget)} / мес.: ${formatRubles(baseBudget)} обычные скидки в ${categoryLimit} из ${catalog.totalCategories} категорий + ${formatRubles(extraBudget)} спецпредложения`,
    catalog.fastTrackSummary,
  ]

  return <CabinetSection title="Подписка" description="Корпоративный тариф и управление подпиской">
    <div className="business-subscription">
      {companies.isPending || tariffs.isPending ? <p className="business-subscription__loading" role="status">Загружаем корпоративный тариф…</p> : null}
      {(companies.isError || tariffs.isError) && <p className="cabinet-data__error" role="alert">Не удалось загрузить данные тарифа. Обновите страницу и попробуйте ещё раз.</p>}

      {companies.isSuccess && availableCompanies.length === 0 && <section className="business-subscription__empty"><span><Building2 size={16} aria-hidden="true" /> Корпоративный кабинет</span><h2>Сначала создайте компанию</h2><p>Для подключения тарифа «Бизнес» необходимо зарегистрировать юридическое лицо или ИП.</p><Link to="/business/company" className="btn btn-blue sm">Создать компанию</Link></section>}

      {companies.isSuccess && company && <>
        {availableCompanies.length > 1 && <div className="business-subscription__selector"><span>Компания</span><Dropdown options={availableCompanies.map(item => ({ value: String(item.id), label: item.name }))} value={String(company.id)} onChange={setCompanyID} /></div>}
        {subscription.isPending && <p className="business-subscription__loading" role="status">Проверяем текущую подписку…</p>}
        {subscription.isError && <p className="cabinet-data__error" role="alert">Не удалось проверить текущую подписку компании.</p>}

        {subscription.isSuccess && subscription.data && (
          <section className="business-subscription__active" aria-label="Управление активной подпиской">
            <div className="business-subscription__active-head">
              <span className="business-subscription__active-icon"><CreditCard size={19} aria-hidden="true" /></span>
              <div>
                <div className="business-subscription__plan-badges">
                  <h2>{subscription.data.tariff_name}</h2>
                  <span className="business-subscription__status">Активна</span>
                </div>
                <p>Разовый 30-дневный период действует до {new Date(subscription.data.current_period_end).toLocaleDateString('ru-RU')}.</p>
              </div>
            </div>

            <div className="business-subscription__stats">
              <div><span>Оплачено мест</span><strong>{subscription.data.seats}</strong></div>
              <div><span>Занято мест</span><strong>{occupiedSeats ?? '—'}</strong></div>
              <div><span>Доступно мест</span><strong>{availableSeats ?? '—'}</strong></div>
            </div>

            <div className="business-subscription__params">
              <span className="business-subscription__params-label">Выбранные категории выгоды</span>
              {subscription.data.selected_categories?.length ? (
                <div className="business-subscription__categories">
                  {subscription.data.selected_categories.map(code => (
                    <span key={code} className="business-subscription__category-chip">
                      {categoryNames[code] ?? code}
                    </span>
                  ))}
                </div>
              ) : (
                <p className="business-subscription__params-note">
                  Действуют {categoryLimit} выбранные категории из {catalog.totalCategories} (до {formatRubles(totalBudget)} / мес.).
                </p>
              )}
            </div>

            <div className="business-subscription__actions">
              <Link to="/business/employees"><Users size={16} aria-hidden="true" /> Сотрудники</Link>
              <Link to="/business/limits"><SlidersHorizontal size={16} aria-hidden="true" /> Выгода и лимиты</Link>
              <Link to="/business/invoices"><FileText size={16} aria-hidden="true" /> Счета и платежи</Link>
            </div>
          </section>
        )}

        <article className="business-subscription__plan">
          <div className="business-subscription__plan-head">
            <div>
              <div className="business-subscription__plan-badges">
                <span className="business-subscription__badge">{catalog.badge}</span>
                {subscription.data && <span className="business-subscription__status">Активна</span>}
              </div>
              <h2>{apiPlan?.name ?? catalog.name}</h2>
              <p>{catalog.overview}</p>
            </div>
            <div className="business-subscription__price">
              <strong>{formatRubles(priceKopecks)}</strong>
              <span>/ мес.</span>
            </div>
          </div>
          <ul>{features.map(feature => <li key={feature}><Check size={16} aria-hidden="true" /><span>{feature}</span></li>)}</ul>
          <div className="business-subscription__plan-actions">
            {subscription.isSuccess && !subscription.data && (
              <Link to={company.role === 'company_admin' ? '/business/subscription/versioned' : '/business/company'} className="btn btn-blue sm">
                Выбрать тариф
              </Link>
            )}
            <Link to="/plans/business" className="business-subscription__more">
              Подробнее <ArrowRight size={15} aria-hidden="true" />
            </Link>
          </div>
        </article>
      </>}
    </div>
  </CabinetSection>
}
