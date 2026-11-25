import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import Button from '../../../components/Button/Button'
import { activateBenefit, loadBenefits } from '../../../api/subscription'
import CabinetSection from '../../shared/CabinetSection/CabinetSection'
import './Benefits.scss'
export default function Benefits() {
  const client = useQueryClient()
  const benefits = useQuery({ queryKey: ['benefits'], queryFn: ({ signal }) => loadBenefits(signal), retry: false })
  const activation = useMutation({ mutationFn: activateBenefit, onSuccess: () => client.invalidateQueries({ queryKey: ['benefits'] }) })
  return <CabinetSection title="Бонусы" description="Доступные бонусы и их лимиты."><div className="cabinet-data">{benefits.isPending && <p role="status">Загружаем бонусы…</p>}{benefits.error instanceof Error && <p className="cabinet-data__error" role="alert">{benefits.error.message}</p>}{benefits.data?.items.map((benefit) => <article className="cabinet-data__card" key={benefit.id}><h3>{benefit.name}</h3><p>{benefit.exclusions}</p><p>Осталось: {benefit.remaining} из {benefit.limit}.</p>{benefit.is_assumption && <p>Условия являются допущением.</p>}{!benefit.active && <Button text={activation.isPending ? 'Активируем…' : 'Активировать'} variant="btn-outline" disabled={!benefit.available || activation.isPending} onClick={() => activation.mutate(benefit.id)} />}</article>)}{benefits.isSuccess && benefits.data.items.length === 0 && <p>Доступных бонусов нет.</p>}</div></CabinetSection>
}
