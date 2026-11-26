import HistoryList from '../History/HistoryList'
import CabinetSection from '../../shared/CabinetSection/CabinetSection'
import './History.scss'
export default function History() {
  return <CabinetSection title="История использования" description="Операции использования бонусов."><HistoryList kind="usage" render={(item) => <article className="cabinet-data__card" key={item.id}><p>Операция №{item.id} · бонус №{item.bonus_id}</p><p>Количество: {item.quantity}</p><p>Экономия: {(item.saved_minor / 100).toLocaleString('ru-RU', { style: 'currency', currency: 'RUB' })}</p>{item.occurred_at && <p>{new Date(item.occurred_at).toLocaleString('ru-RU')}</p>}</article>} /></CabinetSection>
}
