import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  loadExtras, loadMeeting, recordDemoReceipt, redeemExtra, saveExtras, type Extras,
} from '../../../api/subscription'

const money = (minor: number) => (minor / 100).toLocaleString('ru-RU', { style: 'currency', currency: 'RUB' })
const extraKey = ['subscription', 'extras']
const meetingKey = ['subscription', 'meeting']

export function ExtraBenefits({ user }: { user: number }) {
  const query = useQuery({ queryKey: [...extraKey, user], queryFn: ({ signal }) => loadExtras(signal), retry: false })
  return <>
    {query.isPending && <p role="status">Загружаем дополнительные преимущества…</p>}
    {query.isError && <p role="alert">Не удалось загрузить дополнительные преимущества.</p>}
    {query.data && query.data.slots > 0 && <ExtraSelection key={query.data.reset_at ?? ''} user={user} extras={query.data} />}
  </>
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

  return <article className="cabinet-data__card">
    <h3>Дополнительные преимущества</h3>
    <p>Остаток {extras.shared ? 'семейного' : 'дополнительного'} лимита {money(extras.remaining_minor)}.
      {extras.reset_at && ` Действует до ${new Date(extras.reset_at).toLocaleDateString('ru-RU')}.`}</p>
    <p>Демоусловия. Каждое выбранное преимущество доступно один раз за период.
      {extras.shared ? ' Выбор делает владелец Ultra.' : ` Выберите до ${extras.slots}. После первого использования выбор фиксируется до конца периода.`}</p>
    <form onSubmit={event => { event.preventDefault(); choose.mutate(selected) }}>
      <fieldset disabled={busy || !editable}>
        <legend>Преимущества на этот период</legend>
        {extras.options.map(option => <label className="block" key={option.code}>
          <input type="checkbox" checked={selected.includes(option.code)}
            disabled={!selected.includes(option.code) && selected.length >= extras.slots}
            onChange={event => setDraft(event.target.checked
              ? [...selected, option.code] : selected.filter(code => code !== option.code))} />
          {' '}{option.name} · скидка до {money(option.discount_minor)} при демоцене {money(option.price_minor)}
        </label>)}
      </fieldset>
      {editable && <button type="submit" disabled={busy || !draft || selected.length === 0}>Сохранить выбор</button>}
    </form>
    {extras.options.filter(option => extras.selected.includes(option.code)).map(option => (
      <button key={option.code} type="button" disabled={busy || !!draft || extras.used.includes(option.code) || extras.remaining_minor === 0}
        onClick={() => redeem.mutate({ code: option.code, delivery: false }, { onSuccess: setLastSaving })}>
        {extras.used.includes(option.code) ? 'Использовано' : 'Имитировать покупку'} · {option.name}
      </button>
    ))}
    {lastSaving !== undefined && <p role="status">Дополнительная операция №{lastSaving.operation_id} · скидка {money(lastSaving.saved_minor)}.</p>}
    {(choose.isError || redeem.isError) && <p role="alert">Не удалось применить изменение. Проверьте условия и обновите данные.</p>}
  </article>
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
    onSuccess: (data) => { client.setQueryData(queryKey, data); setReference('') },
  })
  const redeem = useRedeem()
  if (query.isError) return <p role="alert">Не удалось загрузить «Почта.Встречу».</p>
  if (!query.data?.eligible) return null
  const meeting = query.data
  return <article className="cabinet-data__card">
    <h3>Почта.Встреча</h3>
    <p>Демоусловия. Три подходящих получения открывают одну скидку {money(meeting.discount_minor)} на доступную доставку на дом.</p>
    <p>Получено {meeting.receipts} из 3.</p>
    {meeting.receipts < 3 && <button type="button" disabled={receive.isPending} onClick={() => {
      const id = reference || crypto.randomUUID()
      setReference(id)
      receive.mutate(id)
    }}>Имитировать получение подходящей посылки</button>}
    {meeting.receipts >= 3 && (meeting.redeemed ? <p>Предложение использовано в этом периоде.</p> : <>
      <p>Демодоставка со скидкой {money(meeting.price_minor - meeting.discount_minor)}.</p>
      <label className="block"><input type="checkbox" checked={delivery} onChange={event => setDelivery(event.target.checked)} />
        {' '}Доставка по адресу доступна в демосценарии</label>
      <button type="button" disabled={!delivery || redeem.isPending} onClick={() => redeem.mutate({ code: 'meeting', delivery })}>Имитировать оплату доставки</button>
    </>)}
    {redeem.data && <p role="status">Операция «Почта.Встреча» №{redeem.data.operation_id} · скидка {money(redeem.data.saved_minor)}.</p>}
    {(receive.isError || redeem.isError) && <p role="alert">Не удалось выполнить демооперацию. Проверьте статус предложения.</p>}
  </article>
}
