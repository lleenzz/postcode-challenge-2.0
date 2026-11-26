import { Link } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import Button from '../../../components/Button/Button'
import { loadSession } from '../../../api/auth'
import { activateBenefit, loadBenefits } from '../../../api/subscription'
import CabinetSection from '../../shared/CabinetSection/CabinetSection'
import { ExtraBenefits, MeetingOffer } from './ExtraBenefits'
import FamilyBenefits from './FamilyBenefits'
import './Benefits.scss'

const money = (value: number) => (value / 100).toLocaleString('ru-RU', { style: 'currency', currency: 'RUB' })

export default function Benefits() {
  const client = useQueryClient()
  const { data: session } = useQuery({ queryKey: ['session'], queryFn: ({ signal }) => loadSession(signal), retry: false })
  const benefits = useQuery({ queryKey: ['benefits'], queryFn: ({ signal }) => loadBenefits(signal), retry: false })
  const activation = useMutation({ mutationFn: activateBenefit, onSuccess: () => client.invalidateQueries({ queryKey: ['benefits'] }) })
  const error = benefits.error ?? activation.error

  return (
    <CabinetSection title="Бонусы" description="Доступные бонусы и их лимиты.">
      <div className="cabinet-data">
        {session && <div className="cabinet-data" key={session.id}>
          <ExtraBenefits user={session.id} />
          <MeetingOffer user={session.id} />
          <FamilyBenefits user={session.id} />
        </div>}
        {benefits.isPending && <p role="status">Загружаем бонусы…</p>}
        {error instanceof Error && <p className="cabinet-data__error" role="alert">{error.message}</p>}
        {benefits.data?.items.map((benefit) => (
          <article className="cabinet-data__card" key={benefit.id}>
            <h3>{benefit.name}</h3>
            {benefit.details.pending_terms?.length ? <p>Условия уточняются.</p> : <p>{benefit.exclusions}</p>}
            {benefit.details.free_calls != null && <p>Первые {benefit.details.free_calls} вызова бесплатно, затем скидка {benefit.details.discount_after_free_calls}% в пределах денежного потолка.</p>}
            {benefit.details.free_calls == null && benefit.details.percent != null && <p>Размер льготы {benefit.details.percent}%.</p>}
            {benefit.details.extra_days != null && <p>Дополнительное хранение {benefit.details.extra_days} дн.</p>}
            {benefit.limit != null && <p>Осталось {benefit.remaining} из {benefit.limit} за период.</p>}
            {benefit.remaining_cap_minor != null && <p>Остаток денежного лимита {money(benefit.remaining_cap_minor)}.</p>}
            {benefit.is_assumption && <p>Условия являются допущением.</p>}
            {benefit.code === 'cashback_points' ? <Link to="/profile/cashback">Перейти к кэшбэку</Link> : !benefit.active && <Button text={activation.isPending ? 'Активируем…' : 'Активировать'} variant="btn-outline" disabled={!benefit.available || activation.isPending} onClick={() => activation.mutate(benefit.id)} />}
          </article>
        ))}
        {benefits.isSuccess && benefits.data.items.length === 0 && <p>Подключённых бонусов по личному тарифу нет.</p>}
      </div>
    </CabinetSection>
  )
}
