import { useState, type ReactNode } from 'react'
import { useQuery } from '@tanstack/react-query'
import { ChevronLeft, ChevronRight, Download, Inbox, RotateCcw } from 'lucide-react'
import { loadBenefits, loadPayments, loadUsage } from '../../../api/subscription'
import type { Benefit, Page, Payment, Usage } from '../../../api/subscription'
import Button from '../../../components/Button/Button'

const pageSize = 20

type Props =
  | {
      kind: 'payments'
      tableHeader?: ReactNode
      render: (item: Payment) => ReactNode
    }
  | {
      kind: 'usage'
      tableHeader?: ReactNode
      render: (item: Usage, bonuses: Map<number, Benefit>) => ReactNode
    }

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
  const hasFilters = Boolean(from || to || filter)

  const list = useQuery<Page<Payment | Usage>>({
    queryKey: [props.kind, search.toString()],
    queryFn: ({ signal }) => (props.kind === 'payments' ? loadPayments(signal, search) : loadUsage(signal, search)),
    enabled: valid,
    retry: false,
  })
  const bonuses = useQuery({
    queryKey: ['benefits'],
    queryFn: ({ signal }) => loadBenefits(signal),
    enabled: props.kind === 'usage',
    retry: false,
  })

  const bonusMap = new Map<number, Benefit>(bonuses.data?.items.map((item) => [item.id, item]) ?? [])

  async function download() {
    setExporting(true)
    setExportError('')
    try {
      const path = props.kind === 'payments' ? 'subscription/payments' : 'usage'
      const response = await fetch(`/api/${path}/export?${filters}`)
      if (!response.ok) {
        throw new Error(response.status === 422 ? 'Сократите период выгрузки.' : 'Не удалось выгрузить историю.')
      }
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

  function resetFilters() {
    setFrom('')
    setTo('')
    setFilter('')
    setPage(0)
  }

  const items = list.data?.items ?? []

  return (
    <div className="history-panel">
      {/* Панель фильтров */}
      <div className="cabinet-data__card history-panel__filters">
        <div className="history-panel__filter-grid">
          <label className="history-panel__field">
            <span>С</span>
            <input
              type="date"
              value={from}
              onChange={(event) => {
                setFrom(event.target.value)
                setPage(0)
              }}
            />
          </label>
          <label className="history-panel__field">
            <span>По</span>
            <input
              type="date"
              value={to}
              onChange={(event) => {
                setTo(event.target.value)
                setPage(0)
              }}
            />
          </label>
          <label className="history-panel__field history-panel__field--select">
            <span>{props.kind === 'payments' ? 'Статус' : 'Бонус'}</span>
            <select
              value={filter}
              onChange={(event) => {
                setFilter(event.target.value)
                setPage(0)
              }}
            >
              <option value="">Все</option>
              {props.kind === 'payments' ? (
                <>
                  <option value="success">Выполнено</option>
                  <option value="fail">Отменено</option>
                  <option value="pending">В обработке</option>
                </>
              ) : (
                bonuses.data?.items.map((b) => (
                  <option key={b.id} value={b.code}>
                    {b.name}
                  </option>
                ))
              )}
            </select>
          </label>
        </div>

        <div className="history-panel__filter-actions">
          {hasFilters && (
            <Button
              type="button"
              variant="btn-outline"
              size="sm"
              icon={<RotateCcw size={14} aria-hidden="true" />}
              text="Сбросить"
              onClick={resetFilters}
            />
          )}
          <Button
            type="button"
            variant="btn-outline"
            size="sm"
            icon={<Download size={15} aria-hidden="true" />}
            text={exporting ? 'Выгружаем…' : 'Выгрузить CSV'}
            disabled={!valid || exporting}
            onClick={() => void download()}
          />
        </div>
      </div>

      {!valid && (
        <div className="cabinet-data__error" role="alert">
          Дата начала должна быть раньше даты окончания или совпадать с ней.
        </div>
      )}
      {exportError && (
        <div className="cabinet-data__error" role="alert">
          {exportError}
        </div>
      )}
      {valid && list.isPending && (
        <div className="cabinet-data__card history-panel__loading" role="status">
          Загружаем историю…
        </div>
      )}
      {list.isError && (
        <div className="cabinet-data__error history-panel__error" role="alert">
          <span>Не удалось загрузить историю.</span>
          <Button type="button" variant="btn-outline" size="sm" text="Повторить" onClick={() => void list.refetch()} />
        </div>
      )}

      {valid && list.isSuccess && items.length === 0 && (
        <div className="cabinet-data__card history-panel__empty">
          <span className="history-panel__empty-icon">
            <Inbox size={20} aria-hidden="true" />
          </span>
          <div>
            <strong>Записей за выбранный период нет.</strong>
            <p>
              {hasFilters
                ? 'Попробуйте расширить даты или сбросить выбранный фильтр.'
                : props.kind === 'payments'
                  ? 'Здесь появятся списания и возвраты по вашей подписке.'
                  : 'Операции появятся после применения бонусов и скидок по тарифу.'}
            </p>
          </div>
        </div>
      )}

      {valid && items.length > 0 && (
        <div className="cabinet-data__card history-panel__table-card">
          {props.tableHeader}
          <div className="history-panel__rows">
            {items.map((item) =>
              'status' in item
                ? props.kind === 'payments' && props.render(item)
                : props.kind === 'usage' && props.render(item, bonusMap),
            )}
          </div>
        </div>
      )}

      <div className="history-panel__pagination">
        <Button
          type="button"
          variant="btn-outline"
          size="sm"
          icon={<ChevronLeft size={15} aria-hidden="true" />}
          text="Назад"
          disabled={page === 0}
          onClick={() => setPage(page - 1)}
        />
        <span className="history-panel__page-label">Страница {page + 1}</span>
        <Button
          type="button"
          variant="btn-outline"
          size="sm"
          icon={<ChevronRight size={15} aria-hidden="true" />}
          text="Далее"
          disabled={!valid || items.length !== pageSize}
          onClick={() => setPage(page + 1)}
        />
      </div>
    </div>
  )
}
