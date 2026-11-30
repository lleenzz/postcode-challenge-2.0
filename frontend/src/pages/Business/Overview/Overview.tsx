import { useEffect, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ArrowRight, Building2, Calculator, Check, CreditCard, PackageCheck, SlidersHorizontal, Sparkles, TrendingUp, Users } from 'lucide-react'
import { Link } from 'react-router-dom'
import { selectConsultationCompany } from '../../../components/Consultation/company'
import Button from '../../../components/Button/Button'
import Dropdown from '../../../components/Dropdown/Dropdown'
import CabinetSection from '../../shared/CabinetSection/CabinetSection'
import { getCsrf, loadSession } from '../../../api/auth'
import { fetchCategories, fetchCompanies, fetchCompanyTariff, fetchTariffs, type Tariff } from '../../../api/economy'
import { readJson } from '../../../api/http'
import { TARIFF_CATALOG, formatRubles } from '../../../data/tariffs'
import './Overview.scss'

interface Company { id: number; name: string; role: 'company_admin' | 'company_user' | 'company_accountant'; required_seats?: number }
interface Usage { budget: { company_remaining_minor: number; department_remaining_minor: number | null; employee_remaining_minor: number | null }; catalog: { code: string; name: string; price_minor: number }[] }
interface CorporateChoice { options: { code: string; name: string; discount_minor: number }[]; selected: string; remaining_minor: number; can_choose: boolean }
interface Receipt { id: number; charged_minor: number; saved_minor: number }

const base = '/api/business/companies'
const rubles = new Intl.NumberFormat('ru-RU', { style: 'currency', currency: 'RUB' })
const money = (minor: number) => rubles.format(minor / 100)

async function get<T>(path: string, signal: AbortSignal) {
  const response = await fetch(path, { signal })
  if (!response.ok) throw new Error('Не удалось загрузить данные компании.')
  return readJson<T>(response)
}

function CompanyExtraChoice({ company, user }: { company: string; user: number }) {
  const client = useQueryClient()
  const [draft, setDraft] = useState<string>()
  const path = `${base}/${company}/extra-choice`
  const queryKey = ['corporate-extra-choice', user, company]
  const query = useQuery({ queryKey, queryFn: ({ signal }) => get<CorporateChoice>(path, signal) })
  const save = useMutation({
    mutationFn: async (service: string) => {
      const { token } = await getCsrf()
      const response = await fetch(path, { method: 'POST', headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': token }, body: JSON.stringify({ service }) })
      if (!response.ok) throw new Error('Не удалось сохранить выбор. После использования льготы выбор фиксируется до конца месяца.')
      return readJson<CorporateChoice>(response)
    },
    onSuccess: data => { client.setQueryData(queryKey, data); setDraft(undefined) },
  })

  if (query.isPending) return <p className="business-overview__hint" role="status">Загружаем категории выгоды…</p>
  if (query.isError) return <p className="cabinet-data__error" role="alert">{query.error.message}</p>
  const state = query.data
  const selected = state.options.find(option => option.code === state.selected)
  return <article className="cabinet-data__card business-overview__choice-card">
    <div className="business-overview__card-head"><span className="business-overview__card-icon business-overview__card-icon--sand"><Sparkles size={18} aria-hidden="true" /></span><div><h3>Категория выгоды компании</h3><p>Остаток общей скидки в текущем месяце — {money(state.remaining_minor)}.</p></div></div>
    <p className="business-overview__choice-value">{selected ? `${selected.name} · ${money(selected.discount_minor)} за единицу` : 'Категория пока не выбрана.'}</p>
    {state.can_choose && <div className="business-overview__choice-form"><div><span className="business-overview__field-label">Выберите категорию</span><Dropdown options={[{ value: '', label: 'Выберите услугу' }, ...state.options.map(option => ({ value: option.code, label: `${option.name} · ${money(option.discount_minor)}` }))]} value={draft ?? state.selected} onChange={setDraft} className="business-overview__dropdown" /></div><Button type="button" text="Сохранить выбор" variant="btn-outline" size="sm" disabled={!draft || draft === state.selected} loading={save.isPending} onClick={() => draft && save.mutate(draft)} /></div>}
    {save.isError && <p className="cabinet-data__error" role="alert">{save.error.message}</p>}
  </article>
}

function DemoUsage({ company, user }: { company: string; user: number }) {
  const client = useQueryClient()
  const [service, setService] = useState('shipping')
  const [attempt, setAttempt] = useState<{ service: string; key: string }>()
  const queryKey = ['corporate-usage', user, company]
  const usage = useQuery({ queryKey, queryFn: ({ signal }) => get<Usage>(`${base}/${company}/usage`, signal) })
  const operation = useMutation({
    mutationFn: async ({ service: selectedService, key }: { service: string; key: string }) => {
      const { token } = await getCsrf()
      const response = await fetch(`${base}/${company}/usage`, { method: 'POST', headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': token, 'Idempotency-Key': key }, body: JSON.stringify({ service: selectedService, quantity: 1 }) })
      if (response.status === 409) throw new Error('Операция не выполнена. Проверьте остаток лимита.')
      if (!response.ok) throw new Error('Не удалось провести операцию.')
      return readJson<Receipt>(response)
    },
    onSuccess: async () => { setAttempt(undefined); await Promise.all([client.invalidateQueries({ queryKey }), client.invalidateQueries({ queryKey: ['corporate-extra-choice', user, company] })]) },
  })
  if (usage.isPending) return <p className="business-overview__hint" role="status">Загружаем остатки бюджета…</p>
  if (usage.isError) return <p className="cabinet-data__error" role="alert">{usage.error.message}</p>
  const { budget, catalog } = usage.data
  const selected = catalog.find(item => item.code === service) ?? catalog[0]
  return <>
    <div className="business-overview__metrics" aria-label="Остатки корпоративных лимитов">
      <article className="cabinet-data__card business-overview__metric"><span className="business-overview__metric-icon"><TrendingUp size={18} aria-hidden="true" /></span><span>Остаток бюджета компании</span><strong>{money(budget.company_remaining_minor)}</strong></article>
      {budget.department_remaining_minor !== null && <article className="cabinet-data__card business-overview__metric"><span className="business-overview__metric-icon"><SlidersHorizontal size={18} aria-hidden="true" /></span><span>Лимит отдела</span><strong>{money(budget.department_remaining_minor)}</strong></article>}
      {budget.employee_remaining_minor !== null && <article className="cabinet-data__card business-overview__metric"><span className="business-overview__metric-icon"><Users size={18} aria-hidden="true" /></span><span>Личный лимит</span><strong>{money(budget.employee_remaining_minor)}</strong></article>}
    </div>
    <article className="cabinet-data__card business-overview__operation-card">
      <div className="business-overview__card-head"><span className="business-overview__card-icon"><PackageCheck size={18} aria-hidden="true" /></span><div><h3>Пробная операция</h3><p>Проверьте расчёт списания и корпоративной скидки по выбранной услуге.</p></div></div>
      {catalog.length > 0 ? <div className="business-overview__choice-form"><div><span className="business-overview__field-label">Услуга</span><Dropdown options={catalog.map(item => ({ value: item.code, label: item.name }))} value={selected?.code ?? ''} disabled={operation.isPending} onChange={value => { setService(value); setAttempt(undefined); operation.reset() }} className="business-overview__dropdown" />{selected && <span className="business-overview__field-hint">Цена до скидки: {money(selected.price_minor)}.</span>}</div><Button type="button" text="Провести операцию" variant="btn-blue" size="sm" disabled={!selected} loading={operation.isPending} onClick={() => { const request = attempt ?? { service: selected.code, key: crypto.randomUUID() }; setAttempt(request); operation.mutate(request) }} /></div> : <p className="business-overview__hint">В каталоге пока нет доступных услуг.</p>}
      {operation.data && <p className="business-overview__receipt" role="status">Операция №{operation.data.id} · Расход {money(operation.data.charged_minor)} · Экономия {money(operation.data.saved_minor)}</p>}
      {operation.isError && <p className="cabinet-data__error" role="alert">{operation.error.message}</p>}
    </article>
  </>
}

function PlanCard({ plan, actionTo }: { plan?: Tariff; actionTo: string }) {
  const catalog = TARIFF_CATALOG.business
  const priceKopecks = plan?.price_kopecks ?? catalog.defaultPriceKopecks
  const includedSeats = plan?.included_seats ?? catalog.includedSeats
  const extraSeatPrice = plan?.extra_seat_price_kopecks ?? catalog.extraSeatPriceKopecks ?? 20000
  const extraSeatBase = plan?.extra_seat_base_budget_kopecks ?? 11500
  const extraSeatExtra = plan?.extra_seat_extra_budget_kopecks ?? 18500
  const baseBudget = plan?.base_budget_kopecks ?? catalog.baseBudgetKopecks
  const extraBudget = plan?.extra_budget_kopecks ?? catalog.extraBudgetKopecks
  const totalBudget = baseBudget + extraBudget
  const categoryLimit = plan?.category_limit ?? catalog.categoryLimit
  const features = [
    `${includedSeats} рабочих мест включено + бесплатный доступ для бухгалтера`,
    `Дополнительное место — ${formatRubles(extraSeatPrice)} / мес. (+${formatRubles(extraSeatBase)} к базовому лимиту и +${formatRubles(extraSeatExtra)} к лимиту акций)`,
    `Лимит выгоды до ${formatRubles(totalBudget)} / мес.: ${formatRubles(baseBudget)} обычные скидки в ${categoryLimit} из ${catalog.totalCategories} категорий + ${formatRubles(extraBudget)} спецпредложения`,
    catalog.fastTrackSummary,
  ]
  return <article className="business-overview__plan-card"><div className="business-overview__plan-head"><div><span className="business-overview__plan-badge">{catalog.badge}</span><h3>{plan?.name ?? catalog.name}</h3><p>{catalog.overview}</p></div><div className="business-overview__plan-price"><strong>{formatRubles(priceKopecks)}</strong><span>/ мес.</span></div></div><ul>{features.map(feature => <li key={feature}><Check size={16} aria-hidden="true" /><span>{feature}</span></li>)}</ul><div className="business-overview__plan-actions"><Link to={actionTo} className="btn btn-blue sm">Выбрать тариф</Link><Link to="/plans/business" className="business-overview__more-link">Подробнее <ArrowRight size={15} aria-hidden="true" /></Link></div></article>
}

function TariffOffer({ plan, actionTo }: { plan?: Tariff; actionTo: string }) {
  return <div className="business-overview__empty-state"><section className="business-overview__hero" aria-labelledby="business-connect-title"><span className="business-overview__hero-badge"><Building2 size={14} aria-hidden="true" /> Корпоративная подписка</span><h2 id="business-connect-title">Подключите Почта Премиум для бизнеса</h2><p>Управляйте лимитами сотрудников, объединяйте отправления в партии, получайте скидки на услуги и закрывающие документы в одном кабинете.</p><div className="business-overview__hero-actions"><Link to="/calculator?mode=b2b" className="business-overview__hero-button business-overview__hero-button--white"><Calculator size={16} aria-hidden="true" /> Рассчитать выгоду</Link><Link to={actionTo} className="business-overview__hero-button business-overview__hero-button--ghost">Выбрать тариф <ArrowRight size={16} aria-hidden="true" /></Link></div></section><section className="business-overview__plan-section"><div className="business-overview__section-head"><h2>Корпоративный тариф</h2><p>Единый тариф для компаний и ИП</p></div><PlanCard plan={plan} actionTo={actionTo} /></section></div>
}

export default function Overview() {
  const { data: session } = useQuery({ queryKey: ['session'], queryFn: ({ signal }) => loadSession(signal), retry: false })
  const [companyID, setCompanyID] = useState('')
  const companies = useQuery({ queryKey: ['business-companies', session?.id, 0], enabled: Boolean(session), queryFn: ({ signal }) => fetchCompanies(0, signal) as Promise<Company[]> })
  const availableCompanies = (companies.data ?? []).filter(company => company.role !== 'company_accountant')
  const selectedCompany = availableCompanies.find(company => String(company.id) === companyID) ?? availableCompanies[0]
  useEffect(() => { if (!companyID && selectedCompany) setCompanyID(String(selectedCompany.id)) }, [companyID, selectedCompany])
  const tariffs = useQuery({ queryKey: ['versioned-tariffs'], enabled: Boolean(session), queryFn: ({ signal }) => fetchTariffs(signal) })
  const businessPlan = tariffs.data?.items.find(item => item.code === 'business')
  const categories = useQuery({ queryKey: ['tariff-categories'], enabled: Boolean(session), queryFn: ({ signal }) => fetchCategories(signal) })
  const categoryNames = Object.fromEntries((categories.data?.items ?? []).map(item => [item.code, item.name]))
  const canManageSubscription = selectedCompany?.role === 'company_admin'
  const subscription = useQuery({
    queryKey: ['versioned-company-subscription', session?.id, String(selectedCompany?.id ?? '')],
    enabled: canManageSubscription,
    queryFn: ({ signal }) => fetchCompanyTariff(selectedCompany!.id, signal),
  })
  const selectCompany = (value: string) => { setCompanyID(value); if (session) selectConsultationCompany(session.id, availableCompanies.find(company => String(company.id) === value)) }
  const activeSubscription = canManageSubscription ? subscription.data : undefined
  const occupiedSeats = selectedCompany?.required_seats ?? null
  const paidSeats = activeSubscription?.seats ?? null
  const seatsAvailable = occupiedSeats !== null && paidSeats !== null ? Math.max(0, paidSeats - occupiedSeats) : null

  return (
    <CabinetSection title="Обзор" description="Корпоративная подписка, экономия и управление привилегиями">
      <div className="business-overview">
        {companies.isPending && <p className="business-overview__loading" role="status">Загружаем корпоративный кабинет…</p>}
        {companies.isError && <div className="cabinet-data__error" role="alert">Не удалось загрузить компании. <Button text="Повторить" variant="btn-outline" size="sm" onClick={() => void companies.refetch()} /></div>}
        {companies.isSuccess && availableCompanies.length === 0 && <TariffOffer plan={businessPlan} actionTo="/business/company" />}
        {companies.isSuccess && selectedCompany && <>
          {availableCompanies.length > 1 && (
            <div className="business-overview__company-selector">
              <span>Компания</span>
              <Dropdown
                options={availableCompanies.map(company => ({ value: String(company.id), label: company.name }))}
                value={String(selectedCompany.id)}
                onChange={selectCompany}
              />
            </div>
          )}
          {subscription.isLoading && <p className="business-overview__loading" role="status">Проверяем подписку компании…</p>}
          {canManageSubscription && subscription.isError && <div className="cabinet-data__error" role="alert">Не удалось загрузить данные подписки. <Button text="Повторить" variant="btn-outline" size="sm" onClick={() => void subscription.refetch()} /></div>}
          {canManageSubscription && subscription.isSuccess && !activeSubscription && (
            <TariffOffer plan={businessPlan} actionTo="/business/subscription" />
          )}
          <div className="business-overview__active-state" key={`${session?.id}:${selectedCompany.id}`}>
            {activeSubscription && (
              <section className="business-overview__hero business-overview__hero--active" aria-label="Текущая корпоративная подписка">
                <div className="business-overview__hero-top">
                  <div>
                    <span className="business-overview__hero-badge">{activeSubscription.tariff_name}</span>
                    <span className="business-overview__status">Активна</span>
                    <h2>{selectedCompany.name}</h2>
                    <p>Оплаченные места: {activeSubscription.seats}. Доступ до {new Date(activeSubscription.current_period_end).toLocaleDateString('ru-RU')}.</p>
                  </div>
                  <Link to="/business/subscription" className="business-overview__hero-button business-overview__hero-button--white">
                    Управлять подпиской <ArrowRight size={16} aria-hidden="true" />
                  </Link>
                </div>
                {Boolean(activeSubscription.selected_categories?.length) && (
                  <div className="business-overview__hero-categories" aria-label="Выбранные категории выгоды">
                    {activeSubscription.selected_categories!.map(code => (
                      <span key={code} className="business-overview__hero-category">
                        {categoryNames[code] ?? code}
                      </span>
                    ))}
                  </div>
                )}
                <div className="business-overview__seats">
                  <span><Users size={16} aria-hidden="true" /> Занято мест: <strong>{occupiedSeats ?? '—'}</strong></span>
                  <span><Users size={16} aria-hidden="true" /> Доступно мест: <strong>{seatsAvailable ?? '—'}</strong></span>
                  <Link to="/business/employees">Управлять сотрудниками</Link>
                </div>
              </section>
            )}
            {session && <>
              <DemoUsage company={String(selectedCompany.id)} user={session.id} />
              <CompanyExtraChoice company={String(selectedCompany.id)} user={session.id} />
            </>}
            {activeSubscription && (
              <div className="business-overview__quick-links">
                <Link to="/business/limits"><SlidersHorizontal size={17} aria-hidden="true" /><span>Выгода и лимиты</span></Link>
                <Link to="/business/employees"><Users size={17} aria-hidden="true" /><span>Сотрудники</span></Link>
                <Link to="/business/subscription"><CreditCard size={17} aria-hidden="true" /><span>Управление подпиской</span></Link>
              </div>
            )}
          </div>
        </>}
      </div>
    </CabinetSection>
  )
}
