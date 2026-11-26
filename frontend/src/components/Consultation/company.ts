import { useSyncExternalStore } from 'react'

interface SelectedCompany {
  user: number
  id: number
  name: string
}

let selected: SelectedCompany | undefined
const listeners = new Set<() => void>()

function subscribe(listener: () => void) {
  listeners.add(listener)
  return () => { listeners.delete(listener) }
}

export function selectConsultationCompany(user: number, company: { id: number; name: string } | undefined) {
  if (!company && selected?.user !== user) return
  selected = company && { user, id: company.id, name: company.name }
  listeners.forEach(listener => listener())
}

export function useConsultationCompany(user?: number) {
  const company = useSyncExternalStore(subscribe, () => selected)
  return company?.user === user ? company : undefined
}
