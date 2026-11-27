import { History as HistoryIcon, Receipt } from 'lucide-react'
import CabinetSection from '../../shared/CabinetSection/CabinetSection'
import ProfileSectionTabs from '../shared/ProfileSectionTabs'
import HistoryList from './HistoryList'
import './History.scss'

const money = (minor: number) => (minor / 100).toLocaleString('ru-RU', { style: 'currency', currency: 'RUB' })

export default function History() {
  const tabs = [
    {
      id: 'usage',
      label: 'Операции по выгоде',
      to: '/profile/history',
      icon: <HistoryIcon size={16} aria-hidden="true" />,
      isActive: true,
    },
    {
      id: 'payments',
      label: 'Списания и чеки',
      to: '/profile/payments',
      icon: <Receipt size={16} aria-hidden="true" />,
      isActive: false,
    },
  ]

  return (
    <CabinetSection
      title="История и платежи"
      description="Операции применения привилегий, списания по подписке и возвраты."
    >
      <ProfileSectionTabs ariaLabel="Разделы истории и платежей" tabs={tabs} />

      <HistoryList
        kind="usage"
        tableHeader={
          <div className="history-panel__table-head history-panel__table-head--usage" aria-hidden="true">
            <span>Дата</span>
            <span>Операция и привилегия</span>
            <span>Кол-во</span>
            <span>Статус</span>
            <span>Экономия</span>
          </div>
        }
        render={(item, bonusMap) => {
          const bonus = bonusMap.get(item.bonus_id)
          const dateLabel = item.occurred_at ? new Date(item.occurred_at).toLocaleString('ru-RU') : '—'

          return (
            <article className="history-panel__row history-panel__row--usage" key={item.id}>
              <div className="history-panel__cell">
                <span className="history-panel__mobile-label">Дата</span>
                <span className="history-panel__date">{dateLabel}</span>
              </div>
              <div className="history-panel__cell history-panel__cell--title">
                <span className="history-panel__mobile-label">Привилегия</span>
                <div>
                  <strong>{bonus?.name ?? `Бонус №${item.bonus_id}`}</strong>
                  <small>Операция №{item.id}</small>
                </div>
              </div>
              <div className="history-panel__cell">
                <span className="history-panel__mobile-label">Количество</span>
                <span>{item.quantity} шт.</span>
              </div>
              <div className="history-panel__cell">
                <span className="history-panel__mobile-label">Статус</span>
                <span className="history-panel__badge history-panel__badge--green">Применён</span>
              </div>
              <div className="history-panel__cell history-panel__cell--amount">
                <span className="history-panel__mobile-label">Экономия</span>
                <strong className={item.saved_minor > 0 ? 'is-green' : ''}>
                  {item.saved_minor > 0 ? `+${money(item.saved_minor)}` : money(item.saved_minor)}
                </strong>
              </div>
            </article>
          )
        }}
      />
    </CabinetSection>
  )
}
