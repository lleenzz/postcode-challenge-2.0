import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { getCsrf, logout } from '../../../api/auth'
import Button from '../../../components/Button/Button'
import CabinetSection from '../../shared/CabinetSection/CabinetSection'
import './Settings.scss'
export default function Settings() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const signOut = useMutation({ mutationFn: logout })
  const [confirmDelete, setConfirmDelete] = useState(false)
  const deletion = useMutation({
    gcTime: 0,
    mutationFn: (password: string) => updateProfile('/api/profile', 'DELETE', { password, confirm: true }),
    onSuccess: async () => {
      await queryClient.cancelQueries()
      queryClient.clear()
      navigate('/auth/login', { replace: true })
    },
  })
  const profile = useQuery({
    queryKey: ['profile'],
    queryFn: async ({ signal }) => {
      const response = await fetch('/api/profile', { signal })
      if (!response.ok) throw new Error('Не удалось загрузить профиль.')
      return await response.json() as { display_name: string; email: string }
    },
    gcTime: 0,
  })
  const save = useMutation({
    mutationFn: async (name: string) => {
      await updateProfile('/api/profile', 'PATCH', { display_name: name })
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['profile'] }),
  })
  const password = useMutation({
    mutationFn: async (form: HTMLFormElement) => {
      const data = new FormData(form)
      await updateProfile('/api/profile/password', 'POST', {
        current_password: data.get('current_password'),
        new_password: data.get('new_password'),
      })
      form.reset()
    },
  })

  const handleLogout = () => signOut.mutate(undefined, {
    onSuccess: async () => {
      await queryClient.setQueryData(['session'], null)
      navigate('/auth/login', { replace: true })
    },
  })

  return <CabinetSection title="Настройки" description="Профиль и безопасность аккаунта.">
    {profile.isPending && <p role="status">Загружаем профиль…</p>}
    {profile.isError && <p role="alert">{profile.error.message} <button onClick={() => void profile.refetch()}>Повторить</button></p>}
    {profile.data && <div className="cabinet-section__notice">
      <h3>Профиль</h3>
      <p>{profile.data.email}</p>
      <form onSubmit={event => {
        event.preventDefault()
        if (!save.isPending) save.mutate(String(new FormData(event.currentTarget).get('display_name') ?? ''))
      }}>
        <label>Имя <input name="display_name" maxLength={80} defaultValue={profile.data.display_name} /></label>
        <button type="submit" disabled={save.isPending}>Сохранить имя</button>
      </form>
      {save.isSuccess && <p role="status">Имя сохранено.</p>}
      {save.isError && <p role="alert">{save.error.message}</p>}
      <h3>Пароль</h3>
      <form onSubmit={event => { event.preventDefault(); if (!password.isPending) password.mutate(event.currentTarget) }}>
        <label>Текущий пароль <input type="password" name="current_password" autoComplete="current-password" required /></label>
        <label>Новый пароль <input type="password" name="new_password" autoComplete="new-password" required minLength={12} /></label>
        <button type="submit" disabled={password.isPending}>Сменить пароль</button>
      </form>
      {password.isSuccess && <p role="status">Пароль изменён. Остальные сессии завершены.</p>}
      {password.isError && <p role="alert">{password.error.message}</p>}
    </div>}
    <PrivacyData />
    <div className="cabinet-section__notice">
      <h3>Удаление аккаунта</h3>
      {!confirmDelete && <button type="button" onClick={() => setConfirmDelete(true)}>Удалить аккаунт</button>}
      {confirmDelete && <form onSubmit={event => {
        event.preventDefault()
        if (!deletion.isPending) deletion.mutate(String(new FormData(event.currentTarget).get('password') ?? ''))
      }}>
        <p>Аккаунт и история будут удалены. Подписка и незавершённые тестовые платежи прекратятся, все устройства выйдут из аккаунта.</p>
        <label>Текущий пароль <input name="password" type="password" autoComplete="current-password" required /></label>
        <label><input type="checkbox" required /> Подтверждаю удаление аккаунта</label>
        <button type="submit" disabled={deletion.isPending}>Удалить окончательно</button>
        <button type="button" disabled={deletion.isPending} onClick={() => { setConfirmDelete(false); deletion.reset() }}>Назад</button>
        {deletion.isError && <p role="alert">{deletion.error.message}</p>}
      </form>}
    </div>
    <div className="cabinet-section__notice" id="support"><h3>Поддержка</h3><p>Для связи с поддержкой будет добавлен отдельный сценарий. Контактные данные пока не опубликованы.</p></div>
    <div className="cabinet-section__notice"><h3>Аккаунт</h3><Button text={signOut.isPending ? 'Выходим…' : 'Выйти из аккаунта'} variant="btn-outline" disabled={signOut.isPending} onClick={handleLogout} />{signOut.isError && <p role="alert">Не удалось завершить сессию. Попробуйте ещё раз.</p>}</div>
  </CabinetSection>
}

function PrivacyData() {
  const [page, setPage] = useState(0)
  const [accepted, setAccepted] = useState(false)
  const client = useQueryClient()
  const feedback = useQuery({
    queryKey: ['profile-feedback'],
    gcTime: 0,
    queryFn: async ({ signal }) => {
      const response = await fetch('/api/profile/consents/feedback', { signal })
      if (!response.ok) throw new Error('Не удалось загрузить согласие на обратную связь.')
      return await response.json() as { state: 'unset' | 'granted' | 'revoked' }
    },
  })
  const setFeedback = useMutation({
    mutationFn: (granted: boolean) => updateProfile('/api/profile/consents/feedback', 'PUT', { granted }),
    onSuccess: async () => {
      setAccepted(false)
      await Promise.all([client.invalidateQueries({ queryKey: ['profile-feedback'] }), client.invalidateQueries({ queryKey: ['profile-consents'] })])
    },
  })
  const consents = useQuery({
    queryKey: ['profile-consents', page],
    queryFn: async ({ signal }) => {
      const response = await fetch(`/api/profile/consents?offset=${page * 20}`, { signal })
      if (!response.ok) throw new Error('Не удалось загрузить согласия.')
      return await response.json() as { purpose: string; version: string; granted_at: string; revoked_at: string | null }[]
    },
    gcTime: 0,
  })
  const labels: Record<string, string> = {
    registration_personal_data: 'Обработка данных при регистрации',
    subscription_terms: 'Условия подписки',
    cabinet_feedback: 'Обратная связь о работе сервиса',
  }
  return <div className="cabinet-section__notice">
    <h3>Согласия и данные</h3>
    {feedback.isPending && <p role="status">Загружаем согласие на обратную связь…</p>}
    {feedback.isError && <p role="alert">{feedback.error.message} <button onClick={() => void feedback.refetch()}>Повторить</button></p>}
    {feedback.data?.state === 'unset' && <form onSubmit={event => { event.preventDefault(); if (accepted && !setFeedback.isPending) setFeedback.mutate(true) }}>
      <label><input type="checkbox" checked={accepted} onChange={event => setAccepted(event.target.checked)} required /> Согласен, чтобы со мной связались по email для обратной связи о работе сервиса.</label>
      <button type="submit" disabled={!accepted || setFeedback.isPending}>Сохранить согласие</button>
    </form>}
    {feedback.data?.state === 'granted' && <button type="button" disabled={setFeedback.isPending} onClick={() => setFeedback.mutate(false)}>Отозвать согласие на обратную связь</button>}
    {feedback.data?.state === 'revoked' && <p role="status">Согласие на обратную связь отозвано.</p>}
    {setFeedback.isError && <p role="alert">{setFeedback.error.message}</p>}
    {consents.isPending && <p role="status">Загружаем согласия…</p>}
    {consents.isError && <p role="alert">{consents.error.message} <button onClick={() => void consents.refetch()}>Повторить</button></p>}
    {consents.data?.length === 0 && <p>На этой странице согласий нет.</p>}
    <ul>{consents.data?.map(item => <li key={item.purpose + ':' + item.version}>
      {labels[item.purpose] ?? item.purpose} · {item.version} · {new Date(item.granted_at).toLocaleString('ru-RU')}
      {item.revoked_at && ` · Отозвано ${new Date(item.revoked_at).toLocaleString('ru-RU')}`}
    </li>)}</ul>
    <button type="button" disabled={page === 0} onClick={() => setPage(page - 1)}>Назад</button>
    <button type="button" disabled={consents.data?.length !== 20} onClick={() => setPage(page + 1)}>Далее</button>
    <p><a href="/api/profile/data" download>Скачать данные аккаунта в JSON</a></p>
  </div>
}

async function updateProfile(path: string, method: string, body: object) {
  const { token } = await getCsrf()
  const response = await fetch(path, {
    method,
    headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': token },
    body: JSON.stringify(body),
  })
  if (response.status === 403 && (method === 'DELETE' || path.endsWith('/password'))) throw new Error('Проверьте текущий пароль и повторите.')
  if (response.status === 429) throw new Error('Слишком много попыток. Повторите через минуту.')
  if (!response.ok) throw new Error('Не удалось сохранить изменения.')
}
