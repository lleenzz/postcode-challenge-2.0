import { useState } from 'react'
import type { ReactNode } from 'react'
import { useQuery } from '@tanstack/react-query'
import { loadBenefits, loadPayments, loadUsage } from '../../../api/subscription'
import type { Page, Payment, Usage } from '../../../api/subscription'

const pageSize = 20

type Props =
  | { kind: 'payments'; render: (item: Payment) => ReactNode }
  | { kind: 'usage'; render: (item: Usage) => ReactNode }

export default function HistoryList(props: Props) {
  const [from, setFrom] = useState('')
  const [to, setTo] = useState('')
  const [filter, setFilter] = useState('')
  const [page, setPage] = useState(0)
  const [exportError, setExportError] = useState('')
  const [exporting, setExporting] = useState(false)
  const filters = new URLSearchParams()
  if (from) filters.set('from', new Date(from + 'T00:00:00').toISOString())
  if (to) {
    const upper = new Date(to + 'T00:00:00')
    upper.setDate(upper.getDate() + 1)
    filters.set('to', upper.toISOString())
  }
  if (filter) filters.set(props.kind === 'payments' ? 'status' : 'bonus_code', filter)
  const search = new URLSearchParams(filters)
  search.set('limit', String(pageSize))
  search.set('offset', String(page * pageSize))
  const valid = !from || !to || from <= to
  const list = useQuery<Page<Payment | Usage>>({
    queryKey: [props.kind, search.toString()],
    queryFn: ({ signal }) => props.kind === 'payments' ? loadPayments(signal, search) : loadUsage(signal, search),
    enabled: valid,
    retry: false,
  })
  const bonuses = useQuery({ queryKey: ['benefits'], queryFn: ({ signal }) => loadBenefits(signal), enabled: props.kind === 'usage' })

  async function download() {
    setExporting(true)
    setExportError('')
    try {
      const path = props.kind === 'payments' ? 'subscription/payments' : 'usage'
      const response = await fetch(`/api/${path}/export?${filters}`)
      if (!response.ok) throw new Error(response.status === 422 ? 'Сократите период выгрузки.' : 'Не удалось выгрузить историю.')
      const url = URL.createObjectURL(await response.blob())
      const link = document.createElement('a')
      link.href = url
      link.download = props.kind + '.csv'
      link.click()
      setTimeout(() => URL.revokeObjectURL(url), 1000)
    } catch (error) {
      setExportError(error instanceof Error ? error.message : 'Не удалось выгрузить историю.')
    } finally {
      setExporting(false)
    }
  }

  return <div className="cabinet-data">
    <div className="cabinet-data__actions">
      <label>С <input type="date" value={from} onChange={e => { setFrom(e.target.value); setPage(0) }} /></label>
      <label>По <input type="date" value={to} onChange={e => { setTo(e.target.value); setPage(0) }} /></label>
      <label>{props.kind === 'payments' ? 'Статус' : 'Бонус'} <select value={filter} onChange={e => { setFilter(e.target.value); setPage(0) }}>
        <option value="">Все</option>
        {props.kind === 'payments' ? <>
          <option value="success">Успешно</option><option value="fail">Отклонено</option><option value="pending">В обработке</option>
        </> : bonuses.data?.items.map(b => <option key={b.id} value={b.code}>{b.name}</option>)}
      </select></label>
      <button type="button" disabled={!valid || exporting} onClick={() => void download()}>Выгрузить CSV</button>
    </div>
    {!valid && <p role="alert">Дата начала должна быть раньше даты окончания или совпадать с ней.</p>}
    {exportError && <p role="alert">{exportError}</p>}
    {valid && list.isPending && <p role="status">Загружаем историю…</p>}
    {list.isError && <p role="alert">Не удалось загрузить историю. <button type="button" onClick={() => void list.refetch()}>Повторить</button></p>}
    {valid && list.data?.items.length === 0 && <p>Записей за выбранный период нет.</p>}
    {valid && list.data?.items.map(item => 'status' in item
      ? props.kind === 'payments' && props.render(item)
      : props.kind === 'usage' && props.render(item))}
    <div className="cabinet-data__actions">
      <button type="button" disabled={page === 0} onClick={() => setPage(page - 1)}>Назад</button>
      <span>Страница {page + 1}</span>
      <button type="button" disabled={!valid || list.data?.items.length !== pageSize} onClick={() => setPage(page + 1)}>Далее</button>
    </div>
  </div>
}
