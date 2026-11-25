import { AuthError, getCsrf } from './auth'
import { readJson } from './http'
import type { Page, Plan } from './subscription'

export interface Experiment {
  variant: 'A' | 'B'
  standard_price_minor: number
  consent_version: string
  is_assumption: boolean
}

export interface PublicPlan extends Plan {
  seats_included: number | null
  extra_seat_price_minor: number | null
}

export interface Metric {
  variant: 'A' | 'B' | 'unattributed'
  event: string
  count: number
  conversion_percent: number | null
}

async function request(path: string, init?: RequestInit) {
  const response = await fetch('/api' + path, init)
  if (!response.ok) throw new AuthError(response.status)
  return response
}

async function post(path: string, body: object, keepalive = false) {
  const { token } = await getCsrf()
  return request(path, {
    method: 'POST', keepalive,
    headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': token },
    body: JSON.stringify(body),
  })
}

export const loadPublicPlans = async (signal: AbortSignal) =>
  readJson<Page<PublicPlan>>(await request('/demand/plans', { signal }))

export async function startVisit(search: string) {
  const params = new URLSearchParams(search)
  const utm: Record<string, string> = {}
  for (const key of ['utm_source', 'utm_medium', 'utm_campaign', 'utm_term', 'utm_content']) {
    const value = params.get(key)
    if (value && /^[a-zA-Z0-9_-]{1,64}$/.test(value)) utm[key] = value
  }
  return readJson<Experiment>(await post('/demand/visit', { utm }))
}

export function track(event: 'plan_select' | 'cta_click', plan = '') {
  void post('/demand/events', { event, plan_code: plan }, true).catch(() => undefined)
}

export const savePreorder = (input: object) => post('/preorders', input)
export const loadMetrics = async (signal: AbortSignal) =>
  readJson<Page<Metric>>(await request('/admin/demand', { signal }))
