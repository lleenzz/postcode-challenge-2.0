import { useQuery } from '@tanstack/react-query'
import { loadPayments } from '../../../api/subscription'
import CabinetSection from '../../shared/CabinetSection/CabinetSection'
import './Payments.scss'
const labels = { success: 'Успешно', fail: 'Не выполнен', pending: 'В обработке' }
export default function Payments() {
  const payments = useQuery({ queryKey: ['payments'], queryFn: ({ signal }) => loadPayments(signal), retry: false })
  return <CabinetSection title="Платежи" description="История демонстрационных списаний и возвратов."><div className="cabinet-data">{payments.isPending && <p role="status">Загружаем платежи…</p>}{payments.error instanceof Error && <p className="cabinet-data__error" role="alert">{payments.error.message}</p>}{payments.data?.items.map((payment) => <article className="cabinet-data__card" key={payment.id}><h3>{payment.kind === 'credit' ? 'Возврат' : 'Списание'} · {labels[payment.status]}</h3><p>{(payment.amount_minor / 100).toLocaleString('ru-RU', { style: 'currency', currency: 'RUB' })}</p>{payment.created_at && <p>{new Date(payment.created_at).toLocaleString('ru-RU')}</p>}{payment.decline_code && <p>Причина: {payment.decline_code}</p>}</article>)}{payments.isSuccess && payments.data.items.length === 0 && <p>Платежей пока нет.</p>}</div></CabinetSection>
}
