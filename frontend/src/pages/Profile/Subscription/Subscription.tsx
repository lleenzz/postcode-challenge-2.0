import { useRef, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ArrowRight, Check, CreditCard, PauseCircle, PlayCircle, Sparkles, Users } from 'lucide-react'
import { loadSession } from '../../../api/auth'
import { fetchTariffs } from '../../../api/economy'
import {
  changeSubscription,
  confirmPlanChange,
  createSubscription,
  exchangeUnusedBudget,
  loadPlanQuote,
  loadPlans,
  loadSubscription,
  loadSummary,
  type PaymentScenario,
  type Plan,
  type PlanQuote,
} from '../../../api/subscription'
import { formatRubles, mergeTariffCatalog, resolveTariffSlug, TARIFF_CATALOG } from '../../../data/tariffs'
import Button from '../../../components/Button/Button'
import Checkbox from '../../../components/Checkbox/Checkbox'
import CabinetSection from '../../shared/CabinetSection/CabinetSection'
import FamilyAccess from './FamilyAccess'
import SubscriptionCategories from './SubscriptionCategories'
import './Subscription.scss'

const STATUS_LABELS: Record<string, string> = {
  pending: 'Ожидает оплаты',
  trial: 'Пробный период',
  active: 'Действует',
  paused: 'На паузе',
  cancelled: 'Отменена',
  expired: 'Завершена',
}

const money = (value: number) => (value / 100).toLocaleString('ru-RU', { style: 'currency', currency: 'RUB' })

function displayPlanName(code?: string, explicitName?: string, apiName?: string): string {
  const slug = resolveTariffSlug(code)
  if (slug && TARIFF_CATALOG[slug]) {
    return TARIFF_CATALOG[slug].name
  }
  return explicitName || apiName || 'Подписка'
}

function PlanTerms({ plan }: { plan: Plan }) {
  const planName = displayPlanName(plan.code, undefined, plan.name)
  return (
    <div className="sub-terms">
      <p className="sub-terms__price">
        <strong>{planName}</strong> · {money(plan.price_minor)} в месяц
      </p>
      <p className="sub-terms__cancel">{plan.cancellation}</p>
      <ul className="sub-terms__list">
        {plan.bonuses.map(({ id, name, details, exclusions }) => (
          <li key={id}>
            <Check size={15} aria-hidden="true" />
            <span>
              <strong>{name}</strong>
              {details.free_calls != null &&
                ` · первые ${details.free_calls} бесплатно, затем скидка ${details.discount_after_free_calls}%`}
              {details.free_calls == null && details.percent != null && ` · ${details.percent}%`}
              {details.monthly_limit != null && ` · до ${details.monthly_limit} за период`}
              {details.extra_days != null && ` · +${details.extra_days} дн.`}
              {details.monthly_cap_minor != null && ` · до ${money(details.monthly_cap_minor)} за период`}
              {details.pending_terms?.length ? ' · Условия уточняются' : exclusions ? ` · ${exclusions}` : ''}
            </span>
          </li>
        ))}
      </ul>
    </div>
  )
}

export default function Subscription() {
  const client = useQueryClient()
  const [params, setParams] = useSearchParams()
  const activeTab = params.get('tab') === 'family' ? 'family' : 'plan'

  const [selectedCode, setSelectedCode] = useState(params.get('plan') ?? '')
  const [acceptedOffer, setAcceptedOffer] = useState('')
  const [step, setStep] = useState<'plan' | 'terms' | 'payment' | 'result'>('plan')
  const [trial, setTrial] = useState(false)
  const [scenario, setScenario] = useState<PaymentScenario>('tok_success')
  const [action, setAction] = useState<'pause' | 'resume' | 'cancel' | null>(null)
  const [days, setDays] = useState(7)
  const attempt = useRef<{ payload: string; key: string } | null>(null)

  const session = useQuery({ queryKey: ['session'], queryFn: ({ signal }) => loadSession(signal), retry: false })
  const versionedTariffs = useQuery({ queryKey: ['versioned-tariffs'], queryFn: ({ signal }) => fetchTariffs(signal), retry: false })
  const plans = useQuery({ queryKey: ['plans'], queryFn: ({ signal }) => loadPlans(signal), retry: false })
  const current = useQuery({
    queryKey: ['subscription'],
    queryFn: ({ signal }) => loadSubscription(signal),
    retry: false,
    refetchInterval: ({ state }) => (state.data?.status === 'pending' ? 5000 : false),
  })
  const summary = useQuery({
    queryKey: ['subscription', 'summary'],
    queryFn: ({ signal }) => loadSummary(signal),
    retry: false,
  })

  const subscription = current.data
  const savings = summary.data && 'saved_minor' in summary.data ? summary.data : undefined
  const currentPlan = plans.data?.items.find(({ code }) => code === subscription?.plan_code)
  const b2cTariffs = mergeTariffCatalog(versionedTariffs.data?.items).filter((item) => !item.isBusiness)
  const subscriptionEnd = subscription?.access_until ?? subscription?.current_period_end ?? null
  const cancelledPeriodEnded =
    subscription?.status === 'cancelled' &&
    Boolean(subscriptionEnd) &&
    Date.parse(subscriptionEnd as string) <= Date.now()
  const cancelledPeriodActive = subscription?.status === 'cancelled' && !cancelledPeriodEnded
  const canJoin = current.isSuccess && (!subscription || subscription.status === 'expired' || cancelledPeriodEnded)
  const canSwitch = subscription?.status === 'active' && !subscription.tariff_version
  const options = plans.data?.items.filter(({ code }) => !canSwitch || code !== subscription.plan_code) ?? []
  const plan = options.find(({ code }) => code === selectedCode)

  const quote = useQuery({
    queryKey: ['plan-quote', subscription?.id, subscription?.plan_code, subscription?.access_until, plan?.code],
    queryFn: ({ signal }) => loadPlanQuote(plan?.code ?? '', signal),
    enabled: canSwitch && Boolean(plan),
    retry: false,
  })

  const offer = canSwitch ? quote.data?.quote : plan && JSON.stringify([plan.code, plan.price_minor, plan.terms_version, trial])
  const accepted = Boolean(offer && offer === acceptedOffer)

  const refresh = () =>
    Promise.all([
      client.invalidateQueries({ queryKey: ['subscription'] }),
      client.invalidateQueries({ queryKey: ['benefits'] }),
      client.invalidateQueries({ queryKey: ['payments'] }),
      client.invalidateQueries({ queryKey: ['plan-quote'] }),
    ])

  const update = useMutation({
    mutationFn: ({ action: nextAction, days: pauseDays }: { action: 'pause' | 'resume' | 'cancel'; days?: number }) =>
      changeSubscription(nextAction, pauseDays),
    onSuccess: () => {
      setAction(null)
      return refresh()
    },
  })

  const exchange = useMutation({
    mutationFn: exchangeUnusedBudget,
    onSuccess: refresh,
  })

  const submit = useMutation({
    mutationFn: ({ selected, priceQuote, tryFirst }: { selected: Plan; priceQuote?: PlanQuote; tryFirst: boolean }) => {
      const payload = JSON.stringify([selected.code, selected.price_minor, selected.terms_version, priceQuote?.quote, tryFirst, scenario])
      if (attempt.current?.payload !== payload) attempt.current = { payload, key: crypto.randomUUID() }
      return priceQuote
        ? confirmPlanChange(priceQuote, attempt.current.key)
        : createSubscription(selected, tryFirst, attempt.current.key, scenario)
    },
    onSuccess: (_, variables) => {
      if (!variables.priceQuote) setStep('result')
      attempt.current = null
      setAcceptedOffer('')
      setSelectedCode('')
      return refresh()
    },
  })

  function switchTab(nextTab: 'plan' | 'family') {
    const nextParams = new URLSearchParams(params)
    if (nextTab === 'family') {
      nextParams.set('tab', 'family')
    } else {
      nextParams.delete('tab')
    }
    setParams(nextParams)
  }

  const error = plans.error ?? current.error ?? submit.error ?? update.error ?? exchange.error
  const currentSlug = resolveTariffSlug(subscription?.plan_code)

  return (
    <CabinetSection title="Подписка" description="Тариф, категории выгоды, автопауза и семейный доступ.">
      <div className="profile-sub">
        {/* Внутренние сегментные табы */}
        <div className="profile-sub__tabs" role="tablist" aria-label="Разделы подписки">
          <button
            type="button"
            role="tab"
            aria-selected={activeTab === 'plan'}
            className={`profile-sub__tab${activeTab === 'plan' ? ' is-active' : ''}`}
            onClick={() => switchTab('plan')}
          >
            <CreditCard size={16} aria-hidden="true" />
            <span>Тариф и категории</span>
          </button>
          <button
            type="button"
            role="tab"
            aria-selected={activeTab === 'family'}
            className={`profile-sub__tab${activeTab === 'family' ? ' is-active' : ''}`}
            onClick={() => switchTab('family')}
          >
            <Users size={16} aria-hidden="true" />
            <span>Семейный доступ</span>
          </button>
        </div>

        {activeTab === 'family' ? (
          session.data ? (
            <FamilyAccess
              userId={session.data.id}
              subscription={subscription}
              canSwitchToLegacyFamily={Boolean(canSwitch && options.some((item) => item.code === 'ultra'))}
              onSelectLegacyFamily={() => {
                setSelectedCode('ultra')
                setAcceptedOffer('')
                switchTab('plan')
              }}
            />
          ) : (
            <div className="cabinet-data__card" role="status">
              Загружаем профиль пользователя…
            </div>
          )
        ) : (
          <div className="profile-sub__content">
            {(plans.isPending || current.isPending) && (
              <div className="cabinet-data__card" role="status">
                Загружаем данные подписки…
              </div>
            )}

            {error instanceof Error && (
              <p className="cabinet-data__error" role="alert">
                {error.message}
              </p>
            )}

            {/* Карточка текущего тарифа */}
            {subscription && (
              <article className="cabinet-data__card profile-sub__current-card">
                <div className="profile-sub__current-top">
                  <div>
                    <span className={`profile-sub__status-pill profile-sub__status-pill--${subscription.status}`}>
                      {STATUS_LABELS[subscription.status]}
                    </span>
                    <h3>
                      {displayPlanName(subscription.plan_code, subscription.tariff_name, currentPlan?.name)} ·{' '}
                      {STATUS_LABELS[subscription.status]}
                    </h3>
                    <p className="profile-sub__current-meta">
                      {money(subscription.price_minor_snapshot)}{' '}
                      {subscription.tariff_version ? 'за 30 дней' : 'в месяц'}
                      {subscription.access_until &&
                        ` · Доступ до ${new Date(subscription.access_until).toLocaleDateString('ru-RU')}.`}
                    </p>
                  </div>

                  {subscription.available_actions.includes('cancel') && (
                    <Button
                      text="Отменить подписку"
                      variant="btn-outline"
                      size="sm"
                      onClick={() => setAction('cancel')}
                      disabled={update.isPending || submit.isPending}
                    />
                  )}
                </div>

                {subscription.status === 'pending' && (
                  <p className="profile-sub__info-note" role="status">
                    Ожидаем подтверждение оплаты. Статус обновится автоматически.
                  </p>
                )}

                {cancelledPeriodActive && (
                  <p className="profile-sub__info-note" role="status">
                    Текущая подписка действует
                    {subscriptionEnd ? ` до ${new Date(subscriptionEnd).toLocaleDateString('ru-RU')}` : ''}. Новый
                    тариф можно оформить после окончания оплаченного периода.
                  </p>
                )}

                {action === 'cancel' && (
                  <form
                    className="profile-sub__confirm-box"
                    onSubmit={(event) => {
                      event.preventDefault()
                      if (!update.isPending) {
                        update.mutate({ action: 'cancel' })
                      }
                    }}
                  >
                    <h4>Подтвердите отмену подписки</h4>
                    <p>
                      Новых списаний не будет.{' '}
                      {subscription.access_until &&
                        `Текущий период заканчивается ${new Date(subscription.access_until).toLocaleDateString('ru-RU')}.`}
                    </p>
                    <div className="cabinet-data__actions">
                      <Button text="Подтвердить" variant="btn-danger-outline" size="sm" type="submit" disabled={update.isPending} />
                      <Button text="Назад" variant="btn-outline" size="sm" type="button" disabled={update.isPending} onClick={() => setAction(null)} />
                    </div>
                  </form>
                )}
              </article>
            )}

            {/* Выбор активных категорий выгоды */}
            {subscription?.tariff_version && subscription.status === 'active' && (
              <SubscriptionCategories key={subscription.id} />
            )}

            {/* Умная автопауза */}
            {subscription && (subscription.available_actions.includes('pause') || subscription.available_actions.includes('resume') || subscription.pause_effective_at || subscription.pause_until) && (
              <article className="cabinet-data__card profile-sub__autopause-card">
                <div className="profile-sub__autopause-head">
                  <span className="profile-sub__autopause-icon">
                    <Sparkles size={18} aria-hidden="true" />
                  </span>
                  <div>
                    <h3>Умная автопауза и заморозка в отпуске</h3>
                    <p>
                      {subscription.tariff_version
                        ? 'Если за 30 дней не было платных операций, подписку можно заморозить по окончании оплаченного периода без потери оставшихся дней.'
                        : `Приостановите подписку на время отпуска${currentPlan ? ` (до ${currentPlan.pause_max_days} дн., 1 раз за ${currentPlan.pause_window_months} мес.)` : ''} — списания не будут происходить до возобновления.`}
                    </p>
                  </div>
                </div>

                {subscription.pause_effective_at && (
                  <p className="profile-sub__info-note" role="status">
                    Пауза начнётся {new Date(subscription.pause_effective_at).toLocaleDateString('ru-RU')}. Доступ сохраняется до конца оплаченного периода.
                  </p>
                )}
                {subscription.pause_until && (
                  <p className="profile-sub__info-note" role="status">
                    Автовозобновление {new Date(subscription.pause_until).toLocaleString('ru-RU')}.
                  </p>
                )}
                {exchange.data && (
                  <p className="profile-sub__info-note" role="status">
                    Скидка {money(exchange.data.amount_minor)} действует до{' '}
                    {new Date(exchange.data.expires_at).toLocaleDateString('ru-RU')}.
                  </p>
                )}

                <div className="cabinet-data__actions">
                  {subscription.available_actions.includes('pause') && (
                    <Button
                      text="Поставить на паузу"
                      variant="btn-outline"
                      size="sm"
                      icon={<PauseCircle size={16} aria-hidden="true" />}
                      onClick={() => setAction('pause')}
                      disabled={update.isPending || submit.isPending}
                    />
                  )}
                  {subscription.available_actions.includes('resume') && (
                    <Button
                      text={subscription.pause_effective_at ? 'Отменить паузу' : 'Возобновить'}
                      variant="btn-blue"
                      size="sm"
                      icon={<PlayCircle size={16} aria-hidden="true" />}
                      onClick={() => setAction('resume')}
                      disabled={update.isPending}
                    />
                  )}
                  {savings?.auto_pause_eligible && !exchange.isSuccess && (
                    <Button
                      text="Обменять остаток на хранение"
                      variant="btn-secondary"
                      size="sm"
                      disabled={exchange.isPending || update.isPending}
                      onClick={() => exchange.mutate()}
                    />
                  )}
                </div>

                {(action === 'pause' || action === 'resume') && (
                  <form
                    className="profile-sub__confirm-box"
                    onSubmit={(event) => {
                      event.preventDefault()
                      if (!update.isPending) {
                        update.mutate({
                          action,
                          days: subscription.tariff_version ? undefined : days,
                        })
                      }
                    }}
                  >
                    <h4>
                      {action === 'pause'
                        ? 'Подтвердите паузу'
                        : subscription.pause_effective_at
                          ? 'Подтвердите отмену паузы'
                          : 'Подтвердите возобновление'}
                    </h4>
                    {action === 'pause' && subscription.tariff_version && (
                      <p>Доступ и бюджеты сохранятся до конца оплаченного периода. Следующее списание отключится.</p>
                    )}
                    {action === 'pause' && !subscription.tariff_version && (
                      <>
                        <p>
                          На паузе списания и бонусы недоступны.
                          {currentPlan && ` Лимит — одна пауза за ${currentPlan.pause_window_months} мес.`}
                        </p>
                        <label className="profile-sub__field">
                          <span>Длительность паузы в днях</span>
                          <input
                            type="number"
                            min={1}
                            max={currentPlan?.pause_max_days}
                            required
                            value={days}
                            onChange={(event) => setDays(event.target.valueAsNumber || 1)}
                          />
                        </label>
                      </>
                    )}
                    {action === 'resume' && subscription.tariff_version && subscription.status === 'paused' && (
                      <p>Оплата {money(subscription.price_minor_snapshot)} откроет новый период на 30 дней.</p>
                    )}
                    <div className="cabinet-data__actions">
                      <Button text="Подтвердить" variant="btn-blue" size="sm" type="submit" disabled={update.isPending} />
                      <Button text="Назад" variant="btn-outline" size="sm" type="button" disabled={update.isPending} onClick={() => setAction(null)} />
                    </div>
                  </form>
                )}
              </article>
            )}

            {/* Актуальная линейка B2C при отсутствии подписки или для сравнения */}
            {(canJoin || subscription?.tariff_version) && (
              <section className="profile-sub__lineup" aria-label="Тарифы Почта Премиум">
                <div className="profile-sub__lineup-head">
                  <h3>{canJoin ? 'Выберите тариф Почта Премиум' : 'Линейка тарифов Почта Премиум'}</h3>
                  <p>
                    {canJoin
                      ? 'Подключите тариф с настраиваемыми категориями выгоды на 30 дней.'
                      : cancelledPeriodActive && subscriptionEnd
                        ? `Текущая подписка действует до ${new Date(subscriptionEnd).toLocaleDateString('ru-RU')}. Новый тариф можно оформить после окончания оплаченного периода.`
                        : 'Смена версионированного тарифа доступна после завершения текущего 30-дневного периода.'}
                  </p>
                </div>

                <div className="profile-sub__tariffs-grid">
                  {b2cTariffs.map((tariff) => {
                    const isCurrent = Boolean(subscription && currentSlug === tariff.slug)
                    return (
                      <article
                        key={tariff.slug}
                        className={`profile-sub__tariff-card${tariff.isRecommended ? ' is-recommended' : ''}${isCurrent ? ' is-current' : ''}`}
                      >
                        <div className="profile-sub__tariff-top">
                          <h4>{tariff.name}</h4>
                          {isCurrent ? (
                            <span className="profile-sub__tariff-pill profile-sub__tariff-pill--active">Текущий</span>
                          ) : tariff.badge ? (
                            <span className="profile-sub__tariff-pill">{tariff.badge}</span>
                          ) : null}
                        </div>
                        <div className="profile-sub__tariff-price">
                          <strong>{formatRubles(tariff.priceKopecks)}</strong>
                          <span>/ мес.</span>
                        </div>
                        <ul className="profile-sub__tariff-features">
                          {tariff.landingFeatures.map((feature) => (
                            <li key={feature}>
                              <Check size={15} aria-hidden="true" />
                              <span>{feature}</span>
                            </li>
                          ))}
                        </ul>
                        <div className="profile-sub__tariff-actions">
                          {canJoin ? (
                            <Link to={`/profile/subscription/versioned?plan=${tariff.slug}`} className="btn btn-blue sm">
                              Подключить
                            </Link>
                          ) : (
                            <Link to={`/plans/${tariff.slug}`} className="btn btn-outline sm">
                              Подробнее
                            </Link>
                          )}
                          <Link to={`/plans/${tariff.slug}`} className="profile-sub__more-link">
                            <span>О тарифе</span>
                            <ArrowRight size={14} aria-hidden="true" />
                          </Link>
                        </div>
                      </article>
                    )
                  })}
                </div>
              </section>
            )}

            {step === 'result' && subscription && (
              <div className="cabinet-data__card" role="status">
                <p>
                  {subscription.status === 'pending'
                    ? 'Платёж принят в обработку.'
                    : subscription.status === 'expired'
                      ? 'Подключение не завершено.'
                      : 'Подписка подключена.'}
                </p>
                {canJoin && (
                  <div className="cabinet-data__actions">
                    <Button text="Начать заново" variant="btn-outline" size="sm" type="button" onClick={() => setStep('plan')} />
                  </div>
                )}
              </div>
            )}

            {/* Быстрое подключение с триалом / смена legacy-тарифа (полная совместимость с API и E2E) */}
            {(canSwitch || (canJoin && step !== 'result')) && options.length > 0 && (
              <article className="cabinet-data__card profile-sub__switch-card">
                <div className="profile-sub__switch-head">
                  <h3>{canSwitch ? 'Смена тарифа' : 'Быстрое подключение с пробным периодом'}</h3>
                  <p>
                    {canSwitch
                      ? 'Перерасчёт стоимости за оставшиеся дни текущего периода выполняется автоматически.'
                      : 'Подключение тарифа с выбором пробного периода и условий оплаты.'}
                  </p>
                </div>

                {(canSwitch || step === 'plan') && (
                  <label className="profile-sub__field">
                    <span>{canSwitch ? 'Новый тариф' : 'Тариф'}</span>
                    <select
                      value={plan?.code ?? ''}
                      onChange={(event) => {
                        setSelectedCode(event.target.value)
                        setAcceptedOffer('')
                        setTrial(false)
                        submit.reset()
                      }}
                      disabled={submit.isPending || update.isPending}
                    >
                      <option value="">Выберите тариф</option>
                      {options.map((offerItem) => (
                        <option value={offerItem.code} key={offerItem.id}>
                          {displayPlanName(offerItem.code, undefined, offerItem.name)} · {money(offerItem.price_minor)} в месяц
                        </option>
                      ))}
                    </select>
                  </label>
                )}

                {canJoin && step === 'plan' && (
                  <div className="cabinet-data__actions">
                    <Button
                      text="Посмотреть условия"
                      variant="btn-outline"
                      size="sm"
                      type="button"
                      disabled={!plan}
                      onClick={() => setStep('terms')}
                    />
                  </div>
                )}

                {plan && (canSwitch || step === 'terms' || step === 'payment') && (
                  <div className="profile-sub__checkout-flow">
                    <PlanTerms plan={plan} />

                    {canJoin && step === 'terms' && plan.trial_days > 0 && (
                      <Checkbox
                        checked={trial}
                        onChange={(event) => {
                          setTrial(event.target.checked)
                          setAcceptedOffer('')
                        }}
                        label={`Начать с пробного периода на ${plan.trial_days} дней`}
                      />
                    )}

                    {canJoin && (
                      <div className="profile-sub__trial-note">
                        <p>Первое списание {trial ? `через ${plan.trial_days} дн. после подключения` : 'при подключении'}.</p>
                        <Link to="/terms#offer">Условия оферты</Link>
                        {!trial && step === 'payment' && (
                          <label className="profile-sub__field">
                            <span>Вариант подтверждения оплаты</span>
                            <select
                              value={scenario}
                              disabled={submit.isPending}
                              onChange={(event) => {
                                setScenario(event.target.value as PaymentScenario)
                                submit.reset()
                              }}
                            >
                              <option value="tok_success">Успешная оплата</option>
                              <option value="tok_fail_card_declined">Отказ в оплате</option>
                              <option value="tok_pending">Ожидание подтверждения</option>
                            </select>
                          </label>
                        )}
                      </div>
                    )}

                    {canSwitch && quote.isFetching && <p role="status">Рассчитываем смену тарифа…</p>}
                    {canSwitch && quote.isError && <p className="cabinet-data__error" role="alert">Не удалось рассчитать смену тарифа.</p>}
                    {canSwitch && quote.data && (
                      <div className="profile-sub__quote-box">
                        <p>
                          <strong>
                            {quote.data.adjustment_minor < 0 ? 'Демонстрационный возврат' : 'К доплате сейчас'}{' '}
                            {money(Math.abs(quote.data.adjustment_minor))}
                          </strong>{' '}
                          за {quote.data.days_remaining} дн.
                        </p>
                        <p>
                          Следующее списание {money(quote.data.price_minor)} ·{' '}
                          {new Date(quote.data.renews_at).toLocaleDateString('ru-RU')}.
                        </p>
                        <p>Использование общих бонусов учитывается до конца текущего периода.</p>
                      </div>
                    )}

                    {(canSwitch || step === 'terms') && (
                      <Checkbox
                        checked={accepted}
                        onChange={(event) => setAcceptedOffer(event.target.checked ? offer ?? '' : '')}
                        label="Принимаю цену, период списания и условия отмены."
                      />
                    )}

                    <div className="cabinet-data__actions">
                      {canJoin && step === 'terms' && (
                        <Button
                          text="Перейти к оплате"
                          variant="btn-blue"
                          size="sm"
                          type="button"
                          disabled={!accepted}
                          onClick={() => setStep('payment')}
                        />
                      )}
                      {canJoin && (
                        <Button
                          text="Назад"
                          variant="btn-outline"
                          size="sm"
                          type="button"
                          disabled={submit.isPending}
                          onClick={() => setStep(step === 'payment' ? 'terms' : 'plan')}
                        />
                      )}
                      {(canSwitch || step === 'payment') && (
                        <Button
                          text={canSwitch ? 'Подтвердить смену тарифа' : 'Подключить'}
                          variant="btn-blue"
                          size="sm"
                          disabled={
                            !accepted ||
                            submit.isPending ||
                            update.isPending ||
                            (canSwitch && (!quote.data || quote.isFetching || quote.isError))
                          }
                          onClick={() =>
                            submit.mutate({
                              selected: plan,
                              priceQuote: canSwitch ? quote.data : undefined,
                              tryFirst: trial,
                            })
                          }
                        />
                      )}
                      {canSwitch && (
                        <Button
                          text="Обновить расчёт"
                          variant="btn-outline"
                          size="sm"
                          onClick={() => {
                            setAcceptedOffer('')
                            submit.reset()
                            void quote.refetch()
                          }}
                          disabled={quote.isFetching || submit.isPending}
                        />
                      )}
                    </div>
                  </div>
                )}
              </article>
            )}

            {plans.isSuccess && plans.data.items.length === 0 && b2cTariffs.length === 0 && (
              <p>Доступных тарифов сейчас нет.</p>
            )}
          </div>
        )}
      </div>
    </CabinetSection>
  )
}
