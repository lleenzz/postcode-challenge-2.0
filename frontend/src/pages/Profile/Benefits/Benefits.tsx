import { Link } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  ArrowRight,
  CheckCircle2,
  Clock,
  Coins,
  Gift,
  ShieldCheck,
  Sparkles,
  Users,
} from 'lucide-react'
import Button from '../../../components/Button/Button'
import { loadSession } from '../../../api/auth'
import { activateBenefit, loadBenefits, loadFamily, loadSummary, type Benefit } from '../../../api/subscription'
import CabinetSection from '../../shared/CabinetSection/CabinetSection'
import ProfileSectionTabs from '../shared/ProfileSectionTabs'
import { ExtraBenefits, MeetingOffer } from './ExtraBenefits'
import './Benefits.scss'

const money = (value: number) => (value / 100).toLocaleString('ru-RU', { style: 'currency', currency: 'RUB' })
const formatDate = (value: string) => new Date(value).toLocaleDateString('ru-RU')

function getBenefitStatus(benefit: Benefit): { label: string; tone: 'active' | 'ready' | 'pending' | 'muted' } {
  if (benefit.details.pending_terms?.length) {
    return { label: 'Условия уточняются', tone: 'pending' }
  }
  if (benefit.active) {
    return { label: 'Активен', tone: 'active' }
  }
  if (benefit.available) {
    return { label: 'Доступен', tone: 'ready' }
  }
  return { label: 'Недоступен', tone: 'muted' }
}

function getBenefitDescription(benefit: Benefit): string {
  if (benefit.details.pending_terms?.length) {
    return 'Подробные правила применения будут добавлены после уточнения условий.'
  }
  const parts: string[] = []
  if (benefit.details.free_calls != null) {
    parts.push(
      `Первые ${benefit.details.free_calls} вызова бесплатно, затем скидка ${benefit.details.discount_after_free_calls}% в пределах денежного лимита.`,
    )
  } else if (benefit.details.percent != null) {
    parts.push(`Размер скидки по привилегии — ${benefit.details.percent}%.`)
  }
  if (benefit.details.extra_days != null) {
    parts.push(`Дополнительный срок хранения: +${benefit.details.extra_days} дн.`)
  }
  if (benefit.exclusions) {
    parts.push(benefit.exclusions)
  }
  return parts.join(' ') || 'Привилегия действует в рамках условий вашего тарифа.'
}

export default function Benefits() {
  const client = useQueryClient()
  const { data: session } = useQuery({
    queryKey: ['session'],
    queryFn: ({ signal }) => loadSession(signal),
    retry: false,
  })
  const summary = useQuery({
    queryKey: ['subscription', 'summary'],
    queryFn: ({ signal }) => loadSummary(signal),
    retry: false,
  })
  const benefits = useQuery({
    queryKey: ['benefits'],
    queryFn: ({ signal }) => loadBenefits(signal),
    retry: false,
  })
  const family = useQuery({
    queryKey: ['subscription', 'family', session?.id],
    queryFn: ({ signal }) => loadFamily(signal),
    enabled: Boolean(session?.id),
    retry: false,
  })
  const activation = useMutation({
    mutationFn: activateBenefit,
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: ['benefits'] })
      void client.invalidateQueries({ queryKey: ['subscription', 'summary'] })
    },
  })

  const sub = summary.data?.subscription ?? null
  const hasBenefits = (benefits.data?.items.length ?? 0) > 0
  const hasFamilyMembership = Boolean(family.data && family.data.owner_id > 0)
  const hasSubscriptionAccess = Boolean(sub || hasBenefits || hasFamilyMembership)
  const hasAssumptions = Boolean(benefits.data?.items.some((item) => item.is_assumption))
  const error = benefits.error ?? activation.error

  const tabs = [
    {
      id: 'bonuses',
      label: 'Лимиты и бонусы',
      to: '/profile/bonuses',
      icon: <Gift size={16} aria-hidden="true" />,
      isActive: true,
    },
    {
      id: 'cashback',
      label: 'Кэшбэк',
      to: '/profile/cashback',
      icon: <Coins size={16} aria-hidden="true" />,
      isActive: false,
    },
  ]

  const familyOwner = Boolean(session && family.data?.owner_id === session.id)
  const familyCount = family.data
    ? familyOwner
      ? 1 + family.data.members.length
      : family.data.owner_id > 0
        ? 1
        : 0
    : 0

  return (
    <CabinetSection
      title="Выгода и кэшбэк"
      description="Лимиты по тарифу, дополнительные привилегии и начисление почтового кэшбэка."
    >
      <ProfileSectionTabs ariaLabel="Разделы выгоды и кэшбэка" tabs={tabs} />

      <div className="profile-benefits">
        {(benefits.isPending || summary.isPending) && (
          <div className="cabinet-data__card profile-benefits__loading" role="status">
            Загружаем лимиты и бонусы…
          </div>
        )}

        {error instanceof Error && (
          <div className="cabinet-data__error" role="alert">
            {error.message}
          </div>
        )}

        {benefits.isSuccess && summary.isSuccess && !hasSubscriptionAccess && (
          <article className="cabinet-data__card profile-benefits__empty">
            <div className="profile-benefits__empty-icon">
              <Sparkles size={22} aria-hidden="true" />
            </div>
            <div className="profile-benefits__empty-body">
              <h2>Подключите Почта Премиум, чтобы открыть лимиты и бонусы</h2>
              <p>
                С активной подпиской вам будут доступны скидки на отправления и упаковку, приоритетное обслуживание без очереди, продление хранения, льготный курьер и повышенный кэшбэк.
              </p>
              <div className="profile-benefits__empty-features">
                <span>
                  <CheckCircle2 size={15} aria-hidden="true" />
                  Скидки до 15% на отправления
                </span>
                <span>
                  <Clock size={15} aria-hidden="true" />
                  Приоритетные визиты без очереди
                </span>
                <span>
                  <ShieldCheck size={15} aria-hidden="true" />
                  Продление хранения и защита
                </span>
              </div>
              <div className="cabinet-data__actions">
                <Link to="/profile/subscription" className="btn btn-blue sm">
                  Перейти к тарифам
                </Link>
                <Link to="/calculator" className="btn btn-outline sm">
                  Рассчитать выгоду
                </Link>
              </div>
            </div>
          </article>
        )}

        {session && hasSubscriptionAccess && (
          <div className="profile-benefits__extras-stack" key={session.id}>
            <ExtraBenefits user={session.id} />
            <MeetingOffer user={session.id} />
          </div>
        )}

        {benefits.data && benefits.data.items.length > 0 && (
          <section aria-label="Бонусы и лимиты по тарифу" className="profile-benefits__section">
            <div className="profile-benefits__section-head">
              <h2>Привилегии и лимиты по тарифу</h2>
              <span className="profile-benefits__count">
                Активно: {benefits.data.items.filter((item) => item.active).length} из {benefits.data.items.length}
              </span>
            </div>

            <div className="profile-benefits__grid">
              {benefits.data.items.map((benefit) => {
                const status = getBenefitStatus(benefit)
                const hasCountLimit = benefit.limit !== null && benefit.remaining !== null && benefit.limit > 0
                const countPercent = hasCountLimit
                  ? Math.min(100, Math.max(0, Math.round(((benefit.remaining ?? 0) / (benefit.limit ?? 1)) * 100)))
                  : 0
                const capTotal = benefit.details.monthly_cap_minor
                const hasCapProgress =
                  benefit.remaining_cap_minor !== null && capTotal !== null && capTotal > 0
                const capPercent = hasCapProgress
                  ? Math.min(100, Math.max(0, Math.round(((benefit.remaining_cap_minor ?? 0) / capTotal) * 100)))
                  : 0

                return (
                  <article className="cabinet-data__card profile-benefits__card" key={benefit.id}>
                    <div className="profile-benefits__card-top">
                      <h3>{benefit.name}</h3>
                      <span className={`profile-benefits__badge profile-benefits__badge--${status.tone}`}>
                        {status.label}
                      </span>
                    </div>

                    <p className="profile-benefits__desc">{getBenefitDescription(benefit)}</p>

                    {(hasCountLimit || benefit.remaining_cap_minor !== null) && (
                      <div className="profile-benefits__meters">
                        {hasCountLimit && (
                          <div className="profile-benefits__meter">
                            <div className="profile-benefits__meter-row">
                              <span>Остаток операций</span>
                              <strong>
                                {benefit.remaining} из {benefit.limit} за период
                              </strong>
                            </div>
                            <div className="profile-benefits__track" aria-hidden="true">
                              <div className="profile-benefits__fill" style={{ width: `${countPercent}%` }} />
                            </div>
                          </div>
                        )}

                        {benefit.remaining_cap_minor !== null && (
                          <div className="profile-benefits__meter">
                            <div className="profile-benefits__meter-row">
                              <span>Денежный лимит</span>
                              <strong>
                                {money(benefit.remaining_cap_minor)}
                                {capTotal ? ` из ${money(capTotal)}` : ''}
                              </strong>
                            </div>
                            {hasCapProgress && (
                              <div className="profile-benefits__track" aria-hidden="true">
                                <div
                                  className="profile-benefits__fill profile-benefits__fill--green"
                                  style={{ width: `${capPercent}%` }}
                                />
                              </div>
                            )}
                          </div>
                        )}
                      </div>
                    )}

                    <div className="profile-benefits__card-footer">
                      <span className="profile-benefits__reset">
                        {benefit.reset_at ? `Сброс лимита: ${formatDate(benefit.reset_at)}` : 'Действует в рамках периода'}
                      </span>

                      {benefit.code === 'cashback_points' ? (
                        <Link to="/profile/cashback" className="profile-benefits__link">
                          <span>Перейти к кэшбэку</span>
                          <ArrowRight size={15} aria-hidden="true" />
                        </Link>
                      ) : !benefit.active ? (
                        <Button
                          text={activation.isPending ? 'Активируем…' : 'Активировать'}
                          variant="btn-outline"
                          size="sm"
                          disabled={!benefit.available || activation.isPending}
                          onClick={() => activation.mutate(benefit.id)}
                        />
                      ) : null}
                    </div>
                  </article>
                )
              })}
            </div>

            {hasAssumptions && (
              <p className="profile-benefits__footnote">
                Тарифные скидки и партнёрские лимиты рассчитаны по допущениям пилотной модели.
              </p>
            )}
          </section>
        )}

        {benefits.isSuccess && benefits.data.items.length === 0 && hasSubscriptionAccess && (
          <div className="cabinet-data__card profile-benefits__note">
            Индивидуальных бонусов к активации по текущему тарифу нет — проверьте выбранные категории в разделе «Подписка».
          </div>
        )}

        {session && hasSubscriptionAccess && (
          <article className="cabinet-data__card profile-benefits__family-summary">
            <div className="profile-benefits__family-left">
              <span className="profile-benefits__family-icon">
                <Users size={18} aria-hidden="true" />
              </span>
              <div>
                <h3>Семейный доступ</h3>
                <p>
                  {family.data?.active
                    ? `Семейный доступ активен${familyCount > 0 ? ` · участников в группе: ${familyCount}` : ''}. Управлять приглашениями и участниками можно в разделе «Подписка».`
                    : 'Приглашение близких, управление участниками и присоединение по коду находятся в разделе «Подписка».'}
                </p>
              </div>
            </div>
            <Link to="/profile/subscription?tab=family" className="profile-benefits__link">
              <span>Семейный доступ — управлять в разделе Подписка</span>
              <ArrowRight size={15} aria-hidden="true" />
            </Link>
          </article>
        )}
      </div>
    </CabinetSection>
  )
}
