import { getCsrf } from './auth'
import { readJson } from './http'

export type Mode = 'b2c' | 'family' | 'b2b'

export interface Tariff {
  code: string
  version: number
  name: string
  audience: Mode
  price_kopecks: number
  base_budget_kopecks?: number
  extra_budget_kopecks?: number
  included_seats: number
  extra_seat_price_kopecks: number | null
  extra_seat_base_budget_kopecks?: number | null
  extra_seat_extra_budget_kopecks?: number | null
  category_limit: number
  is_assumption: boolean
}

export interface Category {
  code: string
  name: string
  available_to_business: boolean
}

export interface EconomyService extends Category { category_code: string }
export interface SeatQuote {
  price_kopecks: number
  base_budget_kopecks: number
  extra_budget_kopecks: number
}

interface Layer1 {
  visit_minutes_saved: number
  employee_minutes_saved: number
  courier_calls_avoided: number
  courier_savings_estimate_kopecks: number
  is_assumption: boolean
  source: string
}

export interface ForecastItem extends SeatQuote {
  code: string
  version: number
  categories: string[]
  base_savings_kopecks: number
  extra_savings_kopecks: number
  net_savings_kopecks: number
  payback_days: number | null
  layer1: Layer1 | null
}

export interface Forecast {
  items: ForecastItem[]
  verdict: 'recommended' | 'downgrade' | 'anti_sale'
  recommended_tariff?: string
}

export interface PlannedOperation {
  service: string
  quantity: number
  price_kopecks: number
  ordinary_discount_kopecks: number
}

export interface Calculation {
  mode: Mode
  seats: number
  selected_tariff: string
  operations: PlannedOperation[]
  layer1: { priority_visits: number; parcels_for_courier: number; courier_call_price_kopecks: number }
}

export interface CheckoutInput {
  plan_code: string
  tariff_version: number
  seats: number
  categories: string[]
  company_id?: number
  confirmed_price_minor: number
  personal_data_consent: boolean
  consent_version: string
}

export interface CheckoutResult {
  id: number
  plan_code: string
  status: 'pending' | 'active'
  current_period_end: string | null
  price_minor_snapshot: number
}

interface Company { id: number; name: string; role: string; required_seats?: number }

const rubles = new Intl.NumberFormat('ru-RU', { style: 'currency', currency: 'RUB' })
export const money = (kopecks: number) => rubles.format(kopecks / 100)

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(`/api${path}`, init)
  if (!response.ok) {
    const payload = await readJson<{ error?: { code?: string } }>(response).catch(() => null)
    const messages: Record<string, string> = {
      PERSONAL_DATA_CONSENT_REQUIRED: 'Для подключения требуется действующее согласие на обработку персональных данных.',
      SUBSCRIPTION_ALREADY_EXISTS: 'Уже есть действующая подписка или платёж в обработке.',
      OFFER_UNAVAILABLE: 'Условия предложения изменились или мест меньше, чем участников компании.',
      INVALID_TARIFF_OPTIONS: 'Проверьте выбранные категории, число мест и подтверждённую цену.',
      PAYMENT_FAILED: 'Тестовый платёж отклонён.',
      TERMS_NOT_ACCEPTED: 'Подтвердите стоимость и условия подписки.',
    }
    throw new Error(messages[payload?.error?.code ?? ''] ?? 'Запрос не выполнен. Проверьте данные и повторите.')
  }
  return readJson<T>(response)
}

async function post<T>(path: string, body: object, key?: string): Promise<T> {
  const { token } = await getCsrf()
  return request<T>(path, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': token, ...(key ? { 'Idempotency-Key': key } : {}) },
    body: JSON.stringify(body),
  })
}

export const fetchTariffs = (signal: AbortSignal) => request<{ items: Tariff[] }>('/tariffs?limit=100', { signal })
export const fetchCategories = (signal: AbortSignal) => request<{ items: Category[] }>('/categories?limit=100', { signal })
export const fetchServices = (signal: AbortSignal) => request<{ items: EconomyService[] }>('/economy/services?limit=100', { signal })
export const fetchCompanies = (after: number, signal: AbortSignal) => request<Company[]>(`/business/companies?after=${after}`, { signal })
export const quoteSeats = (code: string, seats: number, signal: AbortSignal) =>
  request<SeatQuote>(`/tariffs/${encodeURIComponent(code)}/quote?seats=${seats}`, { signal })
export const calculateEconomy = (input: Calculation) => post<Forecast>('/economy/calculate', input)
export const checkoutConsentVersion = 'tariff-checkout-privacy-v1'

export const checkoutTariff = (input: CheckoutInput, key: string) => post<CheckoutResult>('/subscriptions/checkout', {
  ...input, payment_token: 'tok_success', terms_accepted: true, terms_version: 'tariff-30days-v1',
}, key)

export async function fetchCompanyTariff(company: number, signal: AbortSignal) {
  const response = await fetch(`/api/subscriptions/company/${company}`, { signal })
  if (response.status === 404) return null
  if (!response.ok) throw new Error('Не удалось проверить подписку компании.')
  return readJson<{
    tariff_name: string
    seats: number
    current_period_end: string
    selected_categories?: string[]
  }>(response)
}
