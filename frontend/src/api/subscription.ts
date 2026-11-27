import { AuthError, getCsrf } from './auth'
import { readJson } from './http'

const base = '/api'

type Summary = { subscription: null } | {
  subscription: Subscription | null
  family_saved_minor: number
  saved_minor: number
  net_minor: number
  spent_points_minor: number
  points_balance_minor: number
  points_next_expiry: string | null
  period_tariff_minor: number
  total_savings_minor: number
  net_savings_minor: number
  base_budget_remaining_minor: number | null
  extra_budget_remaining_minor: number | null
  auto_pause_eligible: boolean
  shared_budget: boolean
}
export const loadSummary = (signal: AbortSignal) => request<Summary>('/subscription/summary', { signal })

export interface BonusDetails { monthly_limit: number | null; percent: number | null; extra_days: number | null; monthly_cap_minor: number | null; pending_terms?: string[]; free_calls?: number; discount_after_free_calls?: number }
export interface PlanBonus { id: number; code: string; name: string; details: BonusDetails; exclusions: string; is_assumption: boolean }
export interface Plan { id: number; code: string; name: string; price_minor: number; terms_version: string; cancellation: string; trial_days: number; pause_max_days: number; pause_window_months: number; is_assumption: boolean; bonuses: PlanBonus[] }
export interface Subscription { id: number; plan_code: string; tariff_version?: number; tariff_name?: string; status: 'trial' | 'active' | 'paused' | 'cancelled' | 'expired' | 'pending'; period_start: string | null; current_period_end: string | null; access_until: string | null; pause_until: string | null; pause_effective_at?: string; auto_renew: boolean; price_minor_snapshot: number; available_actions: Array<'pause' | 'resume' | 'cancel'> }
export interface Benefit { id: number; code: string; name: string; exclusions: string; is_assumption: boolean; active: boolean; available: boolean; details: BonusDetails; limit: number | null; remaining: number | null; remaining_cap_minor: number | null; reset_at: string | null }
export interface Usage { id: number; bonus_id: number; quantity: number; saved_minor: number; occurred_at: string | null }
export interface Payment { id: number; kind: 'charge' | 'credit'; amount_minor: number; status: 'success' | 'fail' | 'pending'; decline_code: string | null; created_at: string | null }
export interface Page<T> { items: T[]; limit: number; offset: number }

async function request<T>(path: string, init?: RequestInit, optional?: false): Promise<T>
async function request<T>(path: string, init: RequestInit | undefined, optional: true): Promise<T | null>
async function request<T>(path: string, init?: RequestInit, optional = false): Promise<T | null> {
  const response = await fetch(`${base}${path}`, { credentials: 'same-origin', ...init })
  if (optional && response.status === 404) return null
  if (!response.ok) {
    const payload = await readJson<{ error?: { code?: string } }>(response).catch(() => null)
    const errors: Record<string, string> = {
      PAYMENT_REQUIRED: 'Тестовый платёж пока не подтверждён. Повторите попытку возобновления.',
      PAYMENT_FAILED: 'Тестовый платёж отклонён. Выберите другой сценарий и повторите.',
      TRIAL_ALREADY_USED: 'Пробный период уже использован. Подключите тариф без триала.',
      PAUSE_LIMIT_EXCEEDED: 'Срок или число пауз превышает лимит.',
      INVALID_TRANSITION: 'Действие недоступно в текущем состоянии подписки.',
      INVALID_TARIFF_OPTIONS: 'Проверьте доступность и число выбранных категорий.',
    }
    const message = errors[payload?.error?.code ?? '']
    if (message) throw new Error(message)
    throw new AuthError(response.status)
  }
  return readJson<T>(response)
}

async function mutate<T>(path: string, body?: object, idempotencyKey?: string): Promise<T> {
  const { token } = await getCsrf()
  return request<T>(path, {
    method: 'POST',
    headers: { 'X-CSRF-Token': token, ...(body ? { 'Content-Type': 'application/json' } : {}), ...(idempotencyKey ? { 'Idempotency-Key': idempotencyKey } : {}) },
    body: body ? JSON.stringify(body) : undefined,
  }) as Promise<T>
}

export const loadPlans = (signal: AbortSignal) => request<Page<Plan>>('/plans', { signal })
export const loadSubscription = (signal: AbortSignal) => request<Subscription>('/subscription', { signal }, true)
type CategorySelection = { current: string[]; next: string[] | null; limit: number }
export const loadSubscriptionCategories = (signal: AbortSignal) => request<CategorySelection>('/subscription/categories', { signal })
export const scheduleSubscriptionCategories = (categories: string[]) => mutate<CategorySelection>('/subscription/categories', { categories })
export const exchangeUnusedBudget = () => mutate<{ amount_minor: number; expires_at: string }>('/subscription/budget/exchange')
export const loadBenefits = (signal: AbortSignal) => request<Page<Benefit>>('/bonuses', { signal })
export const loadUsage = (signal: AbortSignal, filters = new URLSearchParams()) => request<Page<Usage>>(`/usage?${filters}`, { signal })
export const loadPayments = (signal: AbortSignal, filters = new URLSearchParams()) => request<Page<Payment>>(`/subscription/payments?${filters}`, { signal })
export type PaymentScenario = 'tok_success' | 'tok_fail_card_declined' | 'tok_pending'
export const createSubscription = (plan: Plan, trial: boolean, idempotencyKey: string, paymentToken: PaymentScenario = 'tok_success') => mutate<Subscription>('/subscription', { plan_code: plan.code, payment_token: paymentToken, trial, terms_accepted: true, terms_version: plan.terms_version, confirmed_price_minor: plan.price_minor }, idempotencyKey)
export const changeSubscription = (action: 'pause' | 'resume' | 'cancel', days?: number) => mutate<Subscription>(`/subscription/${action}`, action === 'pause' ? { days } : undefined, action === 'resume' ? crypto.randomUUID() : undefined)
export const activateBenefit = (id: number) => mutate<{ bonus_id: number; active: boolean; reset_at: string | null }>(`/bonuses/${id}/activate`)

export interface PlanQuote { plan_code: string; price_minor: number; adjustment_minor: number; days_remaining: number; renews_at: string; quote: string }
export const loadPlanQuote = (code: string, signal: AbortSignal) => request<PlanQuote>(`/subscription/plan/quote?plan_code=${encodeURIComponent(code)}`, { signal })
export const confirmPlanChange = (quote: PlanQuote, idempotencyKey: string) => mutate<Subscription>('/subscription/plan', { plan_code: quote.plan_code, quote: quote.quote, terms_accepted: true }, idempotencyKey)

export interface ExtraOption { code: string; name: string; price_minor: number; discount_minor: number }
export interface Extras { options: ExtraOption[]; selected: string[]; used: string[]; slots: number; remaining_minor: number; shared: boolean; reset_at: string | null; is_assumption: boolean }
export interface Meeting { eligible: boolean; receipts: number; redeemed: boolean; price_minor: number; discount_minor: number; is_assumption: boolean }
export interface Family { owner_id: number; members: number[]; active: boolean; can_invite: boolean }
export const loadExtras = (signal: AbortSignal) => request<Extras>('/subscription/extras', { signal })
export const saveExtras = (codes: string[]) => mutate<Extras>('/subscription/extras/selection', { codes })
export const redeemExtra = (code: string, key: string, deliveryAvailable = false) =>
  mutate<{ saved_minor: number; operation_id: number }>('/subscription/extras/redeem', { code, delivery_available: deliveryAvailable }, key)
export const loadMeeting = (signal: AbortSignal) => request<Meeting>('/subscription/meeting', { signal })
export const recordDemoReceipt = (reference: string) => mutate<Meeting>('/subscription/meeting/receipts', { reference })
export const loadFamily = (signal: AbortSignal) => request<Family>('/subscription/family', { signal })
export const inviteFamily = () => mutate<{ token: string; expires_at: string }>('/subscription/family/invite')
export const acceptFamily = (token: string) => mutate('/subscription/family/accept', { token })
export const removeFamilyMember = (member_id: number) => mutate('/subscription/family/remove', { member_id })
export const leaveFamily = () => mutate('/subscription/family/leave')
