import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import { Check, Copy, Plus, ShieldCheck, UserCheck, UserMinus, Users } from 'lucide-react'
import {
  acceptFamily,
  inviteFamily,
  leaveFamily,
  loadFamily,
  removeFamilyMember,
  type Subscription,
} from '../../../api/subscription'
import { formatRubles, TARIFF_CATALOG } from '../../../data/tariffs'
import Button from '../../../components/Button/Button'
import Input from '../../../components/Input/Input'
import Modal from '../../../components/Modal/Modal'

interface FamilyAccessProps {
  userId: number
  subscription?: Subscription | null
  canSwitchToLegacyFamily?: boolean
  onSelectLegacyFamily?: () => void
}

export default function FamilyAccess({
  userId,
  subscription,
  canSwitchToLegacyFamily = false,
  onSelectLegacyFamily,
}: FamilyAccessProps) {
  const client = useQueryClient()
  const [tokenInput, setTokenInput] = useState('')
  const [inviteOpen, setInviteOpen] = useState(false)
  const [copied, setCopied] = useState(false)

  const family = useQuery({
    queryKey: ['subscription', 'family', userId],
    queryFn: ({ signal }) => loadFamily(signal),
    retry: false,
  })

  const refresh = () => client.invalidateQueries({ queryKey: ['subscription'] })
  const invite = useMutation({
    mutationFn: inviteFamily,
    gcTime: 0,
    onSuccess: () => setCopied(false),
  })
  const accept = useMutation({
    mutationFn: acceptFamily,
    onSuccess: async () => {
      setTokenInput('')
      await refresh()
    },
  })
  const membership = useMutation({
    mutationFn: (id?: number) => (id === undefined ? leaveFamily() : removeFamilyMember(id)),
    onSuccess: refresh,
  })

  const data = family.data
  const isOwner = data?.owner_id === userId
  const isMember = Boolean(data && data.owner_id > 0 && !isOwner)
  const hasFamilyPlan =
    subscription?.plan_code === 'family' ||
    subscription?.plan_code === 'ultra' ||
    Boolean(data?.active) ||
    isMember

  const busy = invite.isPending || accept.isPending || membership.isPending

  const familyMeta = TARIFF_CATALOG.family
  const usedSeats = isOwner ? 1 + (data?.members.length ?? 0) : isMember ? 1 : 0
  const maxSeats = Math.max(familyMeta.includedSeats, usedSeats + (data?.can_invite ? 1 : 0))
  const progressPercent = Math.min(100, Math.round((usedSeats / maxSeats) * 100))

  function openInviteModal() {
    setCopied(false)
    setInviteOpen(true)
    if (!invite.data && !invite.isPending) {
      invite.mutate()
    }
  }

  async function copyToken(value: string) {
    try {
      await navigator.clipboard.writeText(value)
      setCopied(true)
    } catch {
      setCopied(false)
    }
  }

  return (
    <div className="sub-family">
      {family.isPending && (
        <div className="cabinet-data__card" role="status">
          Загружаем данные семейного доступа…
        </div>
      )}

      {family.isError && (
        <div className="cabinet-data__error" role="alert">
          Не удалось загрузить семейный доступ.
        </div>
      )}

      {data && hasFamilyPlan && (
        <>
          <article className="cabinet-data__card sub-family__summary-card">
            <div className="sub-family__summary-top">
              <div>
                <div className="sub-family__badges">
                  <span className={`sub-family__status${data.active ? ' is-active' : ' is-paused'}`}>
                    {data.active ? 'Семейный доступ действует' : 'Приостановлен до продления у владельца'}
                  </span>
                </div>
                <h3>
                  {isOwner
                    ? `Семейный доступ: ${usedSeats} из ${maxSeats} мест`
                    : 'Вы подключены к семейной подписке'}
                </h3>
                <p>
                  {isOwner
                    ? 'Семейные скидки и выбранные категории действуют для всех участников, а баллы кэшбэка копятся у каждого отдельно.'
                    : 'Вы пользуетесь общими скидками и категориями семьи без списаний с вашей карты.'}
                </p>
              </div>

              {data.can_invite && (
                <Button
                  type="button"
                  variant="btn-blue"
                  size="sm"
                  icon={<Plus size={16} aria-hidden="true" />}
                  text="Пригласить участника"
                  disabled={busy}
                  onClick={openInviteModal}
                />
              )}
            </div>

            {isOwner && (
              <div className="sub-family__progress">
                <div className="sub-family__progress-meta">
                  <span>Занято мест</span>
                  <strong>
                    {usedSeats} из {maxSeats}
                  </strong>
                </div>
                <div className="sub-family__progress-track" aria-hidden="true">
                  <div className="sub-family__progress-fill" style={{ width: `${progressPercent}%` }} />
                </div>
              </div>
            )}
          </article>

          <article className="cabinet-data__card sub-family__members-card">
            <div className="sub-family__members-head">
              <h4>Участники семейной группы</h4>
              {isMember && (
                <Button
                  type="button"
                  variant="btn-danger-outline"
                  size="sm"
                  text="Выйти из семьи"
                  disabled={busy}
                  onClick={() => membership.mutate(undefined)}
                />
              )}
            </div>

            <ul className="sub-family__member-list">
              <li className="sub-family__member-row">
                <div className="sub-family__member-info">
                  <span className="sub-family__member-avatar">
                    <UserCheck size={16} aria-hidden="true" />
                  </span>
                  <div>
                    <strong>{isOwner ? `Вы (Пользователь №${userId})` : `Владелец №${data.owner_id}`}</strong>
                    <span>Управление подпиской и оплата</span>
                  </div>
                </div>
                <span className="sub-family__role-badge sub-family__role-badge--owner">Владелец</span>
              </li>

              {isMember && (
                <li className="sub-family__member-row">
                  <div className="sub-family__member-info">
                    <span className="sub-family__member-avatar">
                      <Users size={16} aria-hidden="true" />
                    </span>
                    <div>
                      <strong>Вы (Участник №{userId})</strong>
                      <span>Доступ к семейным льготам</span>
                    </div>
                  </div>
                  <span className="sub-family__role-badge">Участник</span>
                </li>
              )}

              {isOwner &&
                data.members.map((memberId) => (
                  <li key={memberId} className="sub-family__member-row">
                    <div className="sub-family__member-info">
                      <span className="sub-family__member-avatar">
                        <Users size={16} aria-hidden="true" />
                      </span>
                      <div>
                        <strong>Участник №{memberId}</strong>
                        <span>Подключён к общему бюджету</span>
                      </div>
                    </div>
                    <div className="sub-family__member-actions">
                      <span className="sub-family__role-badge">Участник</span>
                      <button
                        type="button"
                        className="sub-family__remove-btn"
                        disabled={busy}
                        onClick={() => membership.mutate(memberId)}
                      >
                        <UserMinus size={15} aria-hidden="true" />
                        <span>Отключить участника №{memberId}</span>
                      </button>
                    </div>
                  </li>
                ))}
            </ul>

            {isOwner && data.members.length === 0 && (
              <p className="sub-family__empty-hint">
                Пока в семейной группе только вы. Нажмите «+ Пригласить участника», чтобы создать одноразовый код для близкого.
              </p>
            )}
          </article>
        </>
      )}

      {data && !hasFamilyPlan && (
        <article className="cabinet-data__card sub-family__teaser">
          <div className="sub-family__teaser-head">
            <div>
              <span className="sub-family__teaser-badge">
                <Users size={14} aria-hidden="true" />
                <span>До 5 человек в одной подписке</span>
              </span>
              <h3>
                Тариф «{familyMeta.name}» — {formatRubles(familyMeta.defaultPriceKopecks)}/мес.
              </h3>
              <p>{familyMeta.overview}</p>
            </div>
            <div className="sub-family__teaser-price">
              <strong>{formatRubles(familyMeta.defaultPriceKopecks)}</strong>
              <span>/ мес.</span>
            </div>
          </div>

          <ul className="sub-family__teaser-list">
            {familyMeta.landingFeatures.map((item) => (
              <li key={item}>
                <Check size={16} aria-hidden="true" />
                <span>{item}</span>
              </li>
            ))}
            <li>
              <ShieldCheck size={16} aria-hidden="true" />
              <span>Близкие пользуются скидками без списаний с их карт</span>
            </li>
          </ul>

          <div className="cabinet-data__actions">
            {!subscription || subscription.status === 'expired' ? (
              <Link to="/profile/subscription/versioned?plan=family" className="btn btn-blue sm">
                Подключить «Семью»
              </Link>
            ) : canSwitchToLegacyFamily && onSelectLegacyFamily ? (
              <Button
                type="button"
                variant="btn-blue"
                size="sm"
                text="Перейти на тариф «Семья»"
                onClick={onSelectLegacyFamily}
              />
            ) : (
              <Link to="/plans/family" className="btn btn-blue sm">
                Подробнее о тарифе «Семья»
              </Link>
            )}
            <Link to="/plans/family" className="btn btn-outline sm">
              Условия тарифа
            </Link>
          </div>
        </article>
      )}

      {data && (data.owner_id === 0 || (isOwner && data.members.length === 0)) && (
        <article className="cabinet-data__card sub-family__join-card">
          <h4>Присоединиться к семье по коду</h4>
          <p>Если владелец тарифа «Семья» передал вам 26-символьный код приглашения, введите его ниже.</p>
          <form
            className="sub-family__join-form"
            onSubmit={(event) => {
              event.preventDefault()
              accept.mutate(tokenInput.trim().toUpperCase())
            }}
          >
            <Input
              label="Код семейного приглашения"
              required
              value={tokenInput}
              minLength={26}
              maxLength={26}
              autoComplete="off"
              placeholder="Например, ABCDEFGHJKLMNPQRSTUVWXYZ23"
              onChange={(event) => setTokenInput(event.target.value)}
            />
            <Button
              type="submit"
              variant="btn-outline"
              size="sm"
              text={accept.isPending ? 'Подключаем…' : 'Присоединиться к семье'}
              disabled={busy || tokenInput.trim().length < 26}
            />
          </form>
        </article>
      )}

      {(accept.isError || membership.isError || (!inviteOpen && invite.isError)) && (
        <p className="cabinet-data__error" role="alert">
          Не удалось изменить семейный доступ. Проверьте код и состояние подписки.
        </p>
      )}

      <Modal isOpen={inviteOpen} onClose={() => setInviteOpen(false)} title="Пригласить участника">
        <div className="sub-family__modal-body">
          <p className="sub-family__modal-hint">
            Близкий пользуется скидками без списаний с его карты. Одноразовый код действует 24 часа — передайте его только приглашённому человеку.
          </p>

          {invite.isPending && (
            <p className="sub-family__modal-status" role="status">
              Создаём одноразовый код приглашения…
            </p>
          )}

          {invite.isError && (
            <p className="cabinet-data__error" role="alert">
              Не удалось создать приглашение. Проверьте лимит мест и статус подписки.
            </p>
          )}

          {invite.data && (
            <div className="sub-family__invite-box">
              <Input label="Код приглашения" readOnly value={invite.data.token} />
              <div className="sub-family__modal-actions">
                <Button
                  type="button"
                  variant="btn-blue"
                  size="sm"
                  icon={copied ? <Check size={15} aria-hidden="true" /> : <Copy size={15} aria-hidden="true" />}
                  text={copied ? 'Код скопирован' : 'Скопировать код'}
                  onClick={() => void copyToken(invite.data.token)}
                />
                <Button
                  type="button"
                  variant="btn-outline"
                  size="sm"
                  text="Создать новый код"
                  disabled={invite.isPending}
                  onClick={() => invite.mutate()}
                />
              </div>
              <p className="sub-family__modal-expiry">
                Действует до {new Date(invite.data.expires_at).toLocaleString('ru-RU')}
              </p>
            </div>
          )}

          {!invite.data && !invite.isPending && (
            <div className="sub-family__modal-actions">
              <Button
                type="button"
                variant="btn-blue"
                size="sm"
                text="Создать приглашение"
                onClick={() => invite.mutate()}
              />
            </div>
          )}
        </div>
      </Modal>
    </div>
  )
}
