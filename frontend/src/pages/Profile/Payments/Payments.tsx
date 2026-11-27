import { History as HistoryIcon, Receipt } from 'lucide-react'
import CabinetSection from '../../shared/CabinetSection/CabinetSection'
import ProfileSectionTabs from '../shared/ProfileSectionTabs'
import HistoryList from '../History/HistoryList'
import './Payments.scss'

const money = (minor: number) => (minor / 100).toLocaleString('ru-RU', { style: 'currency', currency: 'RUB' })

const STATUS_BADGE: Record<'success' | 'fail' | 'pending', { label: string; modifier: string }> = {
  success: { label: 'Выполнено', modifier: 'green' },
  pending: { label: 'В обработке', modifier: 'pending' },
  fail: { label: 'Отменено', modifier: 'cancelled' },
}

export default function Payments() {
  const tabs = [
    {
      id: 'usage',
      label: 'Операции по выгоде',
      to: '/profile/history',
      icon: <HistoryIcon size={16} aria-hidden="true" />,
      isActive: false,
    },
    {
      id: 'payments',
      label: 'Списания и чеки',
      to: '/profile/payments',
      icon: <Receipt size={16} aria-hidden="true" />,
      isActive: true,
    },
  ]

  return (
    <CabinetSection
      title="История и платежи"
      description="Операции применения привилегий, списания по подписке и возвраты."
    >
      <ProfileSectionTabs ariaLabel="Разделы истории и платежей" tabs={tabs} />

      <HistoryList
        kind="payments"
        tableHeader={
          <div className="history-panel__table-head history-panel__table-head--payments" aria-hidden="true">
            <span>Дата</span>
            <span>Назначение</span>
            <span>Статус</span>
            <span>Сумма</span>
            <span>Чек</span>
          </div>
        }
        render={(payment) => {
          const status = STATUS_BADGE[payment.status]
          const isCredit = payment.kind === 'credit'
          const dateLabel = payment.created_at ? new Date(payment.created_at).toLocaleString('ru-RU') : '—'

          return (
            <article className="history-panel__row history-panel__row--payments" key={payment.id}>
              <div className="history-panel__cell">
                <span className="history-panel__mobile-label">Дата</span>
                <span className="history-panel__date">{dateLabel}</span>
              </div>
              <div className="history-panel__cell history-panel__cell--title">
                <span className="history-panel__mobile-label">Назначение</span>
                <div>
                  <strong>{isCredit ? 'Возврат по подписке' : 'Оплата подписки Почта Премиум'}</strong>
                  {payment.decline_code && <small>Причина: {payment.decline_code}</small>}
                </div>
              </div>
              <div className="history-panel__cell">
                <span className="history-panel__mobile-label">Статус</span>
                <span className={`history-panel__badge history-panel__badge--${status.modifier}`}>
                  {status.label}
                </span>
              </div>
              <div className="history-panel__cell history-panel__cell--amount">
                <span className="history-panel__mobile-label">Сумма</span>
                <strong className={isCredit ? 'is-green' : ''}>
                  {isCredit ? `+${money(payment.amount_minor)}` : money(payment.amount_minor)}
                </strong>
              </div>
              <div className="history-panel__cell history-panel__cell--detail">
                <span className="history-panel__mobile-label">Чек</span>
                <span>Чек №{payment.id}</span>
              </div>
            </article>
          )
        }}
      />
    </CabinetSection>
  )
}
