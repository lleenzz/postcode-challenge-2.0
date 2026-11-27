import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Check, PackageCheck, Sparkles } from 'lucide-react'
import {
  loadExtras,
  loadMeeting,
  recordDemoReceipt,
  redeemExtra,
  saveExtras,
  type Extras,
} from '../../../api/subscription'
import Button from '../../../components/Button/Button'
import Checkbox from '../../../components/Checkbox/Checkbox'

const money = (minor: number) => (minor / 100).toLocaleString('ru-RU', { style: 'currency', currency: 'RUB' })
const extraKey = ['subscription', 'extras']
const meetingKey = ['subscription', 'meeting']

export function ExtraBenefits({ user }: { user: number }) {
  const query = useQuery({
    queryKey: [...extraKey, user],
    queryFn: ({ signal }) => loadExtras(signal),
    retry: false,
  })

  return (
    <>
      {query.isPending && (
        <div className="cabinet-data__card" role="status">
          Загружаем дополнительные преимущества…
        </div>
      )}
      {query.isError && (
        <div className="cabinet-data__error" role="alert">
          Не удалось загрузить дополнительные преимущества.
        </div>
      )}
      {query.data && query.data.slots > 0 && (
        <ExtraSelection key={query.data.reset_at ?? ''} user={user} extras={query.data} />
      )}
    </>
  )
}

function ExtraSelection({ user, extras }: { user: number; extras: Extras }) {
  const client = useQueryClient()
  const [draft, setDraft] = useState<string[]>()
  const [lastSaving, setLastSaving] = useState<{ saved_minor: number; operation_id: number }>()
  const choose = useMutation({
    mutationFn: saveExtras,
    onSuccess: (data) => {
      client.setQueryData([...extraKey, user], data)
      setDraft(undefined)
    },
  })
  const redeem = useRedeem()
  const selected = draft ?? extras.selected
  const editable = !extras.shared && (extras.used.length === 0 || extras.selected.length === 0)
  const busy = choose.isPending || redeem.isPending

  return (
    <article className="cabinet-data__card profile-benefits__extra-card">
      <div className="profile-benefits__extra-head">
        <div className="profile-benefits__extra-title">
          <span className="profile-benefits__extra-icon">
            <Sparkles size={18} aria-hidden="true" />
          </span>
          <div>
            <h3>Дополнительные преимущества</h3>
            <p className="profile-benefits__extra-sub">
              {extras.shared
                ? 'Выбор категорий делает владелец семейной подписки.'
                : `Выберите до ${extras.slots} сервисов на период — после первого применения выбор фиксируется.`}
            </p>
          </div>
        </div>

        <div className="profile-benefits__extra-balance">
          <span>Остаток {extras.shared ? 'семейного' : 'доп.'} лимита</span>
          <strong>{money(extras.remaining_minor)}</strong>
          {extras.reset_at && <small>до {new Date(extras.reset_at).toLocaleDateString('ru-RU')}</small>}
        </div>
      </div>

      <form
        className="profile-benefits__extra-form"
        onSubmit={(event) => {
          event.preventDefault()
          choose.mutate(selected)
        }}
      >
        <fieldset className="profile-benefits__fieldset" disabled={busy || !editable}>
          <legend className="profile-benefits__legend">Преимущества на этот период</legend>
          <div className="profile-benefits__options-grid">
            {extras.options.map((option) => {
              const isChecked = selected.includes(option.code)
              const isOptionDisabled = !isChecked && selected.length >= extras.slots
              return (
                <label
                  className={`profile-benefits__option-card${isChecked ? ' is-selected' : ''}${isOptionDisabled || !editable ? ' is-disabled' : ''}`}
                  key={option.code}
                >
                  <input
                    type="checkbox"
                    className="profile-benefits__option-input"
                    checked={isChecked}
                    disabled={isOptionDisabled}
                    onChange={(event) =>
                      setDraft(
                        event.target.checked
                          ? [...selected, option.code]
                          : selected.filter((code) => code !== option.code),
                      )
                    }
                  />
                  <span className="profile-benefits__option-check" aria-hidden="true">
                    {isChecked && <Check size={14} />}
                  </span>
                  <span className="profile-benefits__option-text">
                    <strong>{option.name}</strong>
                    <small>
                      скидка до {money(option.discount_minor)} при демоцене {money(option.price_minor)}
                    </small>
                  </span>
                </label>
              )
            })}
          </div>
        </fieldset>

        {editable && (
          <div className="profile-benefits__extra-actions">
            <Button
              type="submit"
              variant="btn-blue"
              size="sm"
              text={choose.isPending ? 'Сохраняем…' : 'Сохранить выбор'}
              disabled={busy || !draft || selected.length === 0}
            />
          </div>
        )}
      </form>

      {extras.selected.length > 0 && (
        <div className="profile-benefits__redeem-row">
          {extras.options
            .filter((option) => extras.selected.includes(option.code))
            .map((option) => {
              const isUsed = extras.used.includes(option.code)
              return (
                <Button
                  key={option.code}
                  type="button"
                  variant={isUsed ? 'btn-outline' : 'btn-secondary'}
                  size="sm"
                  text={`${isUsed ? 'Использовано' : 'Оформить покупку'} · ${option.name}`}
                  disabled={busy || !!draft || isUsed || extras.remaining_minor === 0}
                  onClick={() => redeem.mutate({ code: option.code, delivery: false }, { onSuccess: setLastSaving })}
                />
              )
            })}
        </div>
      )}

      {lastSaving !== undefined && (
        <p className="profile-benefits__status" role="status">
          Дополнительная операция №{lastSaving.operation_id} · скидка {money(lastSaving.saved_minor)}.
        </p>
      )}
      {(choose.isError || redeem.isError) && (
        <p className="cabinet-data__error" role="alert">
          Не удалось применить изменение. Проверьте условия и обновите данные.
        </p>
      )}
    </article>
  )
}

function useRedeem() {
  const client = useQueryClient()
  const [keys] = useState(() => new Map<string, string>())
  return useMutation({
    mutationFn: ({ code, delivery }: { code: string; delivery: boolean }) => {
      const operation = `${code}:${delivery}`
      const key = keys.get(operation) ?? crypto.randomUUID()
      keys.set(operation, key)
      return redeemExtra(code, key, delivery)
    },
    onSuccess: async (_, { code, delivery }) => {
      keys.delete(`${code}:${delivery}`)
      await Promise.all([
        client.invalidateQueries({ queryKey: extraKey }),
        client.invalidateQueries({ queryKey: meetingKey }),
        client.invalidateQueries({ queryKey: ['subscription', 'summary'] }),
      ])
    },
  })
}

export function MeetingOffer({ user }: { user: number }) {
  const client = useQueryClient()
  const [delivery, setDelivery] = useState(false)
  const [reference, setReference] = useState('')
  const queryKey = [...meetingKey, user]
  const query = useQuery({ queryKey, queryFn: ({ signal }) => loadMeeting(signal), retry: false })
  const receive = useMutation({
    mutationFn: recordDemoReceipt,
    onSuccess: (data) => {
      client.setQueryData(queryKey, data)
      setReference('')
    },
  })
  const redeem = useRedeem()

  if (query.isError) {
    return (
      <div className="cabinet-data__error" role="alert">
        Не удалось загрузить «Почта.Встречу».
      </div>
    )
  }
  if (!query.data?.eligible) return null

  const meeting = query.data
  const progress = Math.min(100, Math.round((meeting.receipts / 3) * 100))

  return (
    <article className="cabinet-data__card profile-benefits__meeting-card">
      <div className="profile-benefits__extra-head">
        <div className="profile-benefits__extra-title">
          <span className="profile-benefits__extra-icon profile-benefits__extra-icon--sand">
            <PackageCheck size={18} aria-hidden="true" />
          </span>
          <div>
            <h3>Почта.Встреча</h3>
            <p className="profile-benefits__extra-sub">
              Три подходящих получения открывают одну скидку {money(meeting.discount_minor)} на доступную доставку на дом.
            </p>
          </div>
        </div>
        <span className="profile-benefits__badge profile-benefits__badge--active">
          Получено {meeting.receipts} из 3.
        </span>
      </div>

      <div className="profile-benefits__track" aria-hidden="true">
        <div className="profile-benefits__fill" style={{ width: `${progress}%` }} />
      </div>

      {meeting.receipts < 3 && (
        <div className="profile-benefits__extra-actions">
          <Button
            type="button"
            variant="btn-outline"
            size="sm"
            text={receive.isPending ? 'Отмечаем…' : 'Отметить получение подходящей посылки'}
            disabled={receive.isPending}
            onClick={() => {
              const id = reference || crypto.randomUUID()
              setReference(id)
              receive.mutate(id)
            }}
          />
        </div>
      )}

      {meeting.receipts >= 3 &&
        (meeting.redeemed ? (
          <p className="profile-benefits__status" role="status">
            Предложение использовано в этом периоде.
          </p>
        ) : (
          <div className="profile-benefits__meeting-checkout">
            <p>
              Доставка со скидкой: <strong>{money(meeting.price_minor - meeting.discount_minor)}</strong>
            </p>
            <Checkbox
              checked={delivery}
              onChange={(event) => setDelivery(event.target.checked)}
              label="Доставка по адресу доступна в демосценарии"
            />
            <div>
              <Button
                type="button"
                variant="btn-blue"
                size="sm"
                text="Оплатить доставку"
                disabled={!delivery || redeem.isPending}
                onClick={() => redeem.mutate({ code: 'meeting', delivery })}
              />
            </div>
          </div>
        ))}

      {redeem.data && (
        <p className="profile-benefits__status" role="status">
          Операция «Почта.Встреча» №{redeem.data.operation_id} · скидка {money(redeem.data.saved_minor)}.
        </p>
      )}
      {(receive.isError || redeem.isError) && (
        <p className="cabinet-data__error" role="alert">
          Не удалось выполнить операцию. Проверьте статус предложения.
        </p>
      )}
    </article>
  )
}
