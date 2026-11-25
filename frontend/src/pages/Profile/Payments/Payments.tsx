import HistoryList from '../History/HistoryList'
import CabinetSection from '../../shared/CabinetSection/CabinetSection'
import './Payments.scss'
const labels = { success: 'Успешно', fail: 'Не выполнен', pending: 'В обработке' }
export default function Payments() {
  return <CabinetSection title="Платежи" description="История демонстрационных списаний и возвратов."><HistoryList kind="payments" render={(payment) => <article className="cabinet-data__card" key={payment.id}><h3>{payment.kind === 'credit' ? 'Возврат' : 'Списание'} · {labels[payment.status]}</h3><p>{(payment.amount_minor / 100).toLocaleString('ru-RU', { style: 'currency', currency: 'RUB' })}</p>{payment.created_at && <p>{new Date(payment.created_at).toLocaleString('ru-RU')}</p>}{payment.decline_code && <p>Причина: {payment.decline_code}</p>}</article>} /></CabinetSection>
}
