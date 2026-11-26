import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { getCsrf, logout } from '../../../api/auth'
import Button from '../../../components/Button/Button'
import Checkbox from '../../../components/Checkbox/Checkbox'
import Input from '../../../components/Input/Input'
import Modal from '../../../components/Modal/Modal'
import CabinetSection from '../../shared/CabinetSection/CabinetSection'
import './Settings.scss'

type ProfileData = { display_name: string; email: string }

export default function Settings() {
  const navigate = useNavigate(); const client = useQueryClient()
  const [passwordOpen, setPasswordOpen] = useState(false); const [deleteOpen, setDeleteOpen] = useState(false)
  const profile = useQuery({ queryKey: ['profile'], gcTime: 0, queryFn: async ({ signal }) => {
    const response = await fetch('/api/profile', { signal }); if (!response.ok) throw new Error('Не удалось загрузить профиль.')
    return await response.json() as ProfileData
  } })
  const save = useMutation({ mutationFn: (display_name: string) => updateProfile('/api/profile', 'PATCH', { display_name }), onSuccess: () => client.invalidateQueries({ queryKey: ['profile'] }) })
  const signOut = useMutation({ mutationFn: logout, onSuccess: () => { client.setQueryData(['session'], null); navigate('/auth/login', { replace: true }) } })
  const password = useMutation({ mutationFn: (form: HTMLFormElement) => {
    const data = new FormData(form); return updateProfile('/api/profile/password', 'POST', { current_password: data.get('current_password'), new_password: data.get('new_password') })
  }, onSuccess: () => setPasswordOpen(false) })
  const deletion = useMutation({ mutationFn: (password: string) => updateProfile('/api/profile', 'DELETE', { password, confirm: true }), onSuccess: async () => { await client.cancelQueries(); client.clear(); navigate('/auth/login', { replace: true }) } })

  return <CabinetSection title="Настройки" description="Управление профилем и безопасностью аккаунта.">
    {profile.isPending && <p role="status">Загружаем профиль…</p>}
    {profile.isError && <p role="alert">{profile.error.message}</p>}
    {profile.data && <section className="settings-card" aria-labelledby="personal-title">
      <h2 id="personal-title">Личные данные</h2>
      <form className="settings-card__fields" onSubmit={event => { event.preventDefault(); if (!save.isPending) save.mutate(String(new FormData(event.currentTarget).get('display_name') ?? '')) }}>
        <Input label="Email" type="email" value={profile.data.email} disabled autoComplete="email" />
        <div className="settings-card__name-field"><Input label="Имя" name="display_name" defaultValue={profile.data.display_name} maxLength={80} autoComplete="name" /><Button text={save.isPending ? 'Сохраняем…' : 'Сохранить изменения'} type="submit" disabled={save.isPending} /></div>
      </form>
      {save.isSuccess && <p className="settings-card__status" role="status">Изменения сохранены.</p>}{save.isError && <p className="settings-card__error" role="alert">{save.error.message}</p>}
    </section>}
    <section className="settings-card settings-card--split" aria-labelledby="security-title"><div><h2 id="security-title">Безопасность</h2><h3>Пароль</h3><p>Изменение пароля аккаунта</p></div><Button text="Сменить пароль" variant="btn-outline" onClick={() => { password.reset(); setPasswordOpen(true) }} /></section>
    <FeedbackConsent />
    <section className="settings-card" aria-labelledby="account-title"><h2 id="account-title">Управление аккаунтом</h2><div className="settings-card__actions"><Button text={signOut.isPending ? 'Выходим…' : 'Выйти из аккаунта'} variant="btn-outline" disabled={signOut.isPending} onClick={() => signOut.mutate()} /><Button text="Удалить аккаунт" variant="btn-danger-outline" onClick={() => { deletion.reset(); setDeleteOpen(true) }} /></div>{signOut.isError && <p className="settings-card__error" role="alert">Не удалось завершить сессию. Попробуйте ещё раз.</p>}<a className="settings-card__download" href="/api/profile/data" download>Скачать данные аккаунта</a></section>
    <PasswordModal isOpen={passwordOpen} onClose={() => setPasswordOpen(false)} mutation={password} />
    <DeleteModal isOpen={deleteOpen} onClose={() => setDeleteOpen(false)} mutation={deletion} />
  </CabinetSection>
}

function FeedbackConsent() {
  const client = useQueryClient()
  const feedback = useQuery({ queryKey: ['profile-feedback'], gcTime: 0, queryFn: async ({ signal }) => { const response = await fetch('/api/profile/consents/feedback', { signal }); if (!response.ok) throw new Error('Не удалось загрузить согласие на обратную связь.'); return await response.json() as { state: 'unset' | 'granted' | 'revoked' } } })
  const update = useMutation({ mutationFn: (granted: boolean) => updateProfile('/api/profile/consents/feedback', 'PUT', { granted }), onSuccess: () => client.invalidateQueries({ queryKey: ['profile-feedback'] }) })
  return <section className="settings-card" aria-labelledby="consents-title"><h2 id="consents-title">Согласия</h2>{feedback.isPending && <p role="status">Загружаем согласие…</p>}{feedback.isError && <p className="settings-card__error" role="alert">{feedback.error.message}</p>}{feedback.data && <Checkbox label="Согласен, чтобы со мной связывались по email для обратной связи о работе сервиса" checked={feedback.data.state === 'granted'} disabled={update.isPending} onChange={event => update.mutate(event.target.checked)} />}{update.isError && <p className="settings-card__error" role="alert">{update.error.message}</p>}</section>
}

function PasswordModal({ isOpen, onClose, mutation }: { isOpen: boolean; onClose: () => void; mutation: ReturnType<typeof useMutation<void, Error, HTMLFormElement>> }) {
  return <Modal isOpen={isOpen} onClose={onClose} title="Сменить пароль"><form className="settings-modal__form" onSubmit={event => { event.preventDefault(); if (!mutation.isPending) mutation.mutate(event.currentTarget) }}><Input label="Текущий пароль" type="password" name="current_password" autoComplete="current-password" required /><Input label="Новый пароль" type="password" name="new_password" autoComplete="new-password" minLength={12} required /><p className="text-caption text-secondary">Пароль должен содержать не менее 12 символов.</p>{mutation.isError && <p className="settings-card__error" role="alert">{mutation.error.message}</p>}<div className="settings-card__actions"><Button text={mutation.isPending ? 'Сохраняем…' : 'Сохранить пароль'} type="submit" disabled={mutation.isPending} /><Button text="Отмена" variant="btn-outline" type="button" disabled={mutation.isPending} onClick={onClose} /></div></form></Modal>
}

function DeleteModal({ isOpen, onClose, mutation }: { isOpen: boolean; onClose: () => void; mutation: ReturnType<typeof useMutation<void, Error, string>> }) {
  const [confirmed, setConfirmed] = useState(false)
  useEffect(() => { if (!isOpen) setConfirmed(false) }, [isOpen])
  return <Modal isOpen={isOpen} onClose={onClose} title="Удалить аккаунт"><form className="settings-modal__form" onSubmit={event => { event.preventDefault(); if (confirmed && !mutation.isPending) mutation.mutate(String(new FormData(event.currentTarget).get('password') ?? '')) }}><p>Аккаунт и история будут удалены. Подписка и незавершённые тестовые платежи прекратятся, все устройства выйдут из аккаунта.</p><Input label="Текущий пароль" type="password" name="password" autoComplete="current-password" required /><Checkbox label="Подтверждаю удаление аккаунта" checked={confirmed} onChange={event => setConfirmed(event.target.checked)} required />{mutation.isError && <p className="settings-card__error" role="alert">{mutation.error.message}</p>}<div className="settings-card__actions"><Button text={mutation.isPending ? 'Удаляем…' : 'Удалить аккаунт'} variant="btn-danger-outline" type="submit" disabled={!confirmed || mutation.isPending} /><Button text="Отмена" variant="btn-outline" type="button" disabled={mutation.isPending} onClick={onClose} /></div></form></Modal>
}

async function updateProfile(path: string, method: string, body: object) {
  const { token } = await getCsrf(); const response = await fetch(path, { method, headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': token }, body: JSON.stringify(body) })
  if (response.status === 403 && (method === 'DELETE' || path.endsWith('/password'))) throw new Error('Проверьте текущий пароль и повторите.')
  if (response.status === 429) throw new Error('Слишком много попыток. Повторите через минуту.')
  if (!response.ok) throw new Error('Не удалось сохранить изменения.')
}
