import { useQuery } from '@tanstack/react-query'
import { loadUsage } from '../../../api/subscription'
import CabinetSection from '../../shared/CabinetSection/CabinetSection'
import './History.scss'
export default function History() {
  const usage = useQuery({ queryKey: ['usage'], queryFn: ({ signal }) => loadUsage(signal), retry: false })
  return <CabinetSection title="История использования" description="Операции использования бонусов."><div className="cabinet-data">{usage.isPending && <p role="status">Загружаем историю…</p>}{usage.error instanceof Error && <p className="cabinet-data__error" role="alert">{usage.error.message}</p>}{usage.data?.items.map((item) => <article className="cabinet-data__card" key={item.id}><p>Бонус №{item.bonus_id}</p><p>Количество: {item.quantity}</p><p>Экономия: {(item.saved_minor / 100).toLocaleString('ru-RU', { style: 'currency', currency: 'RUB' })}</p>{item.occurred_at && <p>{new Date(item.occurred_at).toLocaleString('ru-RU')}</p>}</article>)}{usage.isSuccess && usage.data.items.length === 0 && <p>История использования пока пуста.</p>}</div></CabinetSection>
}
