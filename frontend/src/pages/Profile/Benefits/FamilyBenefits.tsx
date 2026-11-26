import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { acceptFamily, inviteFamily, leaveFamily, loadFamily, removeFamilyMember } from '../../../api/subscription'

export default function FamilyBenefits({ user }: { user: number }) {
  const client = useQueryClient()
  const [token, setToken] = useState('')
  const family = useQuery({ queryKey: ['subscription', 'family', user],
    queryFn: ({ signal }) => loadFamily(signal), retry: false })
  const refresh = () => client.invalidateQueries({ queryKey: ['subscription'] })
  const invite = useMutation({ mutationFn: inviteFamily, gcTime: 0 })
  const accept = useMutation({ mutationFn: acceptFamily, onSuccess: async () => { setToken(''); await refresh() } })
  const membership = useMutation({ mutationFn: (id?: number) => id === undefined ? leaveFamily() : removeFamilyMember(id), onSuccess: refresh })
  const data = family.data
  const owner = data?.owner_id === user
  const busy = invite.isPending || accept.isPending || membership.isPending

  return <article className="cabinet-data__card">
    <h3>Семейный доступ Ultra</h3>
    {family.isPending && <p role="status">Загружаем семейный доступ…</p>}
    {family.isError && <p role="alert">Не удалось загрузить семейный доступ.</p>}
    {data && <>
      <p>До пяти человек с общим лимитом дополнительных преимуществ. У каждого свой кэшбэк и баланс баллов.</p>
      {data.owner_id > 0 && <p>{data.active ? 'Семейный доступ действует.' : 'Семейный доступ приостановлен до восстановления Ultra у владельца.'}</p>}
      {owner && <ul>
        {data.members.map(id => <li key={id}>Участник №{id}{' '}
          <button type="button" disabled={busy} onClick={() => membership.mutate(id)}>Отключить участника №{id}</button>
        </li>)}
      </ul>}
      {data.can_invite && <button type="button" disabled={busy} onClick={() => invite.mutate()}>Создать приглашение</button>}
      {owner && data.can_invite && invite.data && <div>
        <p>Одноразовый код действует 24 часа. Передайте его только приглашённому участнику.</p>
        <label className="block">Код приглашения <input readOnly value={invite.data.token} /></label>
      </div>}
      {data.owner_id > 0 && !owner && <button type="button" disabled={busy} onClick={() => membership.mutate(undefined)}>Выйти из семьи</button>}
      {(data.owner_id === 0 || owner && data.members.length === 0) && <form onSubmit={event => { event.preventDefault(); accept.mutate(token.trim().toUpperCase()) }}>
        <label className="block">Код семейного приглашения <input required value={token} minLength={26} maxLength={26}
          autoComplete="off" onChange={event => setToken(event.target.value)} /></label>
        <button type="submit" disabled={busy}>Присоединиться к семье</button>
      </form>}
    </>}
    {(invite.isError || accept.isError || membership.isError) && <p role="alert">Не удалось изменить семейный доступ. Проверьте код и состояние подписки.</p>}
  </article>
}
