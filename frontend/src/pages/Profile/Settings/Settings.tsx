import { useEffect, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link, useNavigate } from 'react-router-dom'
import { Bell, Download, Lock, LogOut, ShieldAlert, User } from 'lucide-react'
import { getCsrf, logout } from '../../../api/auth'
import Button from '../../../components/Button/Button'
import Checkbox from '../../../components/Checkbox/Checkbox'
import Input from '../../../components/Input/Input'
import Modal from '../../../components/Modal/Modal'
import CabinetSection from '../../shared/CabinetSection/CabinetSection'
import './Settings.scss'

type ProfileData = { display_name: string; email: string }

export default function Settings() {
  const navigate = useNavigate()
  const client = useQueryClient()
  const [passwordOpen, setPasswordOpen] = useState(false)
  const [deleteOpen, setDeleteOpen] = useState(false)

  const profile = useQuery({
    queryKey: ['profile'],
    gcTime: 0,
    queryFn: async ({ signal }) => {
      const response = await fetch('/api/profile', { signal })
      if (!response.ok) throw new Error('Не удалось загрузить профиль.')
      return (await response.json()) as ProfileData
    },
  })

  const save = useMutation({
    mutationFn: (display_name: string) => updateProfile('/api/profile', 'PATCH', { display_name }),
    onSuccess: () => client.invalidateQueries({ queryKey: ['profile'] }),
  })

  const signOut = useMutation({
    mutationFn: logout,
    onSuccess: () => {
      client.setQueryData(['session'], null)
      navigate('/auth/login', { replace: true })
    },
  })

  const password = useMutation({
    mutationFn: (payload: { current_password: string; new_password: string }) =>
      updateProfile('/api/profile/password', 'POST', payload),
    onSuccess: () => setPasswordOpen(false),
  })

  const deletion = useMutation({
    mutationFn: (passwordValue: string) => updateProfile('/api/profile', 'DELETE', { password: passwordValue, confirm: true }),
    onSuccess: async () => {
      await client.cancelQueries()
      client.clear()
      navigate('/auth/login', { replace: true })
    },
  })

  return (
    <CabinetSection title="Настройки" description="Личные данные, уведомления, безопасность и управление аккаунтом.">
      <div className="profile-settings">
        {profile.isPending && (
          <div className="cabinet-data__card profile-settings__loading" role="status">
            Загружаем профиль…
          </div>
        )}

        {profile.isError && (
          <div className="cabinet-data__error" role="alert">
            {profile.error.message}
          </div>
        )}

        <div className="profile-settings__grid">
          {/* 1. Личные данные */}
          {profile.data && (
            <section className="cabinet-data__card profile-settings__card" aria-labelledby="personal-title">
              <div className="profile-settings__card-head">
                <span className="profile-settings__icon profile-settings__icon--blue">
                  <User size={18} aria-hidden="true" />
                </span>
                <div>
                  <h2 id="personal-title">Личные данные</h2>
                  <p>Имя в личном кабинете и контактный адрес аккаунта</p>
                </div>
              </div>

              <form
                className="profile-settings__form"
                onSubmit={(event) => {
                  event.preventDefault()
                  if (!save.isPending) {
                    save.mutate(String(new FormData(event.currentTarget).get('display_name') ?? ''))
                  }
                }}
              >
                <Input label="Email" type="email" value={profile.data.email} disabled autoComplete="email" />
                <Input
                  label="Имя"
                  name="display_name"
                  defaultValue={profile.data.display_name}
                  maxLength={80}
                  autoComplete="name"
                />
                <div className="profile-settings__actions">
                  <Button
                    text={save.isPending ? 'Сохраняем…' : 'Сохранить изменения'}
                    type="submit"
                    size="sm"
                    disabled={save.isPending}
                  />
                </div>
              </form>

              {save.isSuccess && (
                <p className="profile-settings__status" role="status">
                  Изменения сохранены.
                </p>
              )}
              {save.isError && (
                <p className="cabinet-data__error" role="alert">
                  {save.error.message}
                </p>
              )}
            </section>
          )}

          {/* 2. Уведомления и приватность */}
          <FeedbackConsent />

          {/* 3. Безопасность */}
          <section className="cabinet-data__card profile-settings__card" aria-labelledby="security-title">
            <div className="profile-settings__card-head">
              <span className="profile-settings__icon profile-settings__icon--blue">
                <Lock size={18} aria-hidden="true" />
              </span>
              <div>
                <h2 id="security-title">Безопасность</h2>
                <p>Пароль от аккаунта и защита входа</p>
              </div>
            </div>

            <div className="profile-settings__security-box">
              <div>
                <h3>Пароль аккаунта</h3>
                <p>Используйте надёжный пароль длиной не менее 12 символов.</p>
              </div>
              <Button
                text="Сменить пароль"
                variant="btn-outline"
                size="sm"
                onClick={() => {
                  password.reset()
                  setPasswordOpen(true)
                }}
              />
            </div>

            {password.isSuccess && (
              <p className="profile-settings__status" role="status">
                Пароль успешно обновлён.
              </p>
            )}
          </section>

          {/* 4. Сессия и аккаунт */}
          <section className="cabinet-data__card profile-settings__card" aria-labelledby="account-title">
            <div className="profile-settings__card-head">
              <span className="profile-settings__icon profile-settings__icon--sand">
                <ShieldAlert size={18} aria-hidden="true" />
              </span>
              <div>
                <h2 id="account-title">Сессия и аккаунт</h2>
                <p>Завершение текущей сессии или полное удаление аккаунта</p>
              </div>
            </div>

            <div className="profile-settings__actions">
              <Button
                text={signOut.isPending ? 'Выходим…' : 'Выйти из аккаунта'}
                variant="btn-outline"
                size="sm"
                icon={<LogOut size={15} aria-hidden="true" />}
                disabled={signOut.isPending}
                onClick={() => signOut.mutate()}
              />
              <Button
                text="Удалить аккаунт"
                variant="btn-danger-outline"
                size="sm"
                onClick={() => {
                  deletion.reset()
                  setDeleteOpen(true)
                }}
              />
            </div>

            {signOut.isError && (
              <p className="cabinet-data__error" role="alert">
                Не удалось завершить сессию. Попробуйте ещё раз.
              </p>
            )}
          </section>
        </div>

        <PasswordModal isOpen={passwordOpen} onClose={() => setPasswordOpen(false)} mutation={password} />
        <DeleteModal isOpen={deleteOpen} onClose={() => setDeleteOpen(false)} mutation={deletion} />
      </div>
    </CabinetSection>
  )
}

function FeedbackConsent() {
  const client = useQueryClient()
  const feedback = useQuery({
    queryKey: ['profile-feedback'],
    gcTime: 0,
    queryFn: async ({ signal }) => {
      const response = await fetch('/api/profile/consents/feedback', { signal })
      if (!response.ok) throw new Error('Не удалось загрузить согласие на обратную связь.')
      return (await response.json()) as { state: 'unset' | 'granted' | 'revoked' }
    },
  })
  const update = useMutation({
    mutationFn: (granted: boolean) => updateProfile('/api/profile/consents/feedback', 'PUT', { granted }),
    onSuccess: () => client.invalidateQueries({ queryKey: ['profile-feedback'] }),
  })

  return (
    <section className="cabinet-data__card profile-settings__card" aria-labelledby="consents-title">
      <div className="profile-settings__card-head">
        <span className="profile-settings__icon profile-settings__icon--green">
          <Bell size={18} aria-hidden="true" />
        </span>
        <div>
          <h2 id="consents-title">Уведомления и приватность</h2>
          <p>Обратная связь и управление персональными данными по 152-ФЗ</p>
        </div>
      </div>

      {feedback.isPending && (
        <p className="profile-settings__muted" role="status">
          Загружаем настройки согласий…
        </p>
      )}
      {feedback.isError && (
        <p className="cabinet-data__error" role="alert">
          {feedback.error.message}
        </p>
      )}

      {feedback.data && (
        <label className="profile-settings__toggle-row">
          <span className="profile-settings__toggle-text">
            Согласен, чтобы со мной связывались по email для обратной связи о работе сервиса
          </span>
          <span className="profile-settings__switch">
            <input
              type="checkbox"
              className="profile-settings__switch-input"
              checked={feedback.data.state === 'granted'}
              disabled={update.isPending}
              onChange={(event) => update.mutate(event.target.checked)}
            />
            <span className="profile-settings__switch-track" aria-hidden="true">
              <span className="profile-settings__switch-thumb" />
            </span>
          </span>
        </label>
      )}

      {update.isError && (
        <p className="cabinet-data__error" role="alert">
          {update.error.message}
        </p>
      )}

      <div className="profile-settings__privacy-box">
        <p>
          Обработка персональных данных выполняется по 152-ФЗ в целях работы аккаунта и подписки. Вы можете в любой момент выгрузить архив своих данных.
        </p>
        <div className="profile-settings__privacy-links">
          <a className="btn btn-outline sm" href="/api/profile/data" download>
            <Download size={15} aria-hidden="true" />
            <span>Скачать данные аккаунта</span>
          </a>
          <Link to="/terms" className="profile-settings__terms-link">
            Условия обработки ПДн →
          </Link>
        </div>
      </div>
    </section>
  )
}

function PasswordModal({
  isOpen,
  onClose,
  mutation,
}: {
  isOpen: boolean
  onClose: () => void
  mutation: ReturnType<typeof useMutation<void, Error, { current_password: string; new_password: string }>>
}) {
  const [validationError, setValidationError] = useState('')

  useEffect(() => {
    if (!isOpen) setValidationError('')
  }, [isOpen])

  return (
    <Modal isOpen={isOpen} onClose={onClose} title="Сменить пароль">
      <form
        className="settings-modal__form"
        onSubmit={(event) => {
          event.preventDefault()
          const form = new FormData(event.currentTarget)
          const currentPassword = String(form.get('current_password') ?? '')
          const newPassword = String(form.get('new_password') ?? '')

          if (newPassword.length < 12) {
            setValidationError('Новый пароль должен содержать не менее 12 символов.')
            return
          }
          if (newPassword === currentPassword) {
            setValidationError('Новый пароль должен отличаться от текущего.')
            return
          }
          setValidationError('')
          if (!mutation.isPending) {
            mutation.mutate({ current_password: currentPassword, new_password: newPassword })
          }
        }}
      >
        <Input
          label="Текущий пароль"
          type="password"
          name="current_password"
          autoComplete="current-password"
          required
          onChange={() => setValidationError('')}
        />
        <Input
          label="Новый пароль"
          type="password"
          name="new_password"
          autoComplete="new-password"
          minLength={12}
          required
          onChange={() => setValidationError('')}
        />
        <p className="text-caption text-secondary">Пароль должен содержать не менее 12 символов.</p>
        {(validationError || mutation.isError) && (
          <p className="cabinet-data__error" role="alert">
            {validationError || mutation.error?.message}
          </p>
        )}
        <div className="profile-settings__actions">
          <Button
            text={mutation.isPending ? 'Сохраняем…' : 'Сохранить пароль'}
            type="submit"
            size="sm"
            disabled={mutation.isPending}
          />
          <Button
            text="Отмена"
            variant="btn-outline"
            type="button"
            size="sm"
            disabled={mutation.isPending}
            onClick={onClose}
          />
        </div>
      </form>
    </Modal>
  )
}

function DeleteModal({
  isOpen,
  onClose,
  mutation,
}: {
  isOpen: boolean
  onClose: () => void
  mutation: ReturnType<typeof useMutation<void, Error, string>>
}) {
  const [confirmed, setConfirmed] = useState(false)
  useEffect(() => {
    if (!isOpen) setConfirmed(false)
  }, [isOpen])

  return (
    <Modal isOpen={isOpen} onClose={onClose} title="Удалить аккаунт">
      <form
        className="settings-modal__form"
        onSubmit={(event) => {
          event.preventDefault()
          if (confirmed && !mutation.isPending) {
            mutation.mutate(String(new FormData(event.currentTarget).get('password') ?? ''))
          }
        }}
      >
        <p className="profile-settings__modal-warn">
          Аккаунт и история операций будут удалены без возможности восстановления. Активная подписка прекратится, а все текущие сессии будут завершены.
        </p>
        <Input label="Текущий пароль" type="password" name="password" autoComplete="current-password" required />
        <Checkbox
          label="Подтверждаю удаление аккаунта"
          checked={confirmed}
          onChange={(event) => setConfirmed(event.target.checked)}
          required
        />
        {mutation.isError && (
          <p className="cabinet-data__error" role="alert">
            {mutation.error.message}
          </p>
        )}
        <div className="profile-settings__actions">
          <Button
            text={mutation.isPending ? 'Удаляем…' : 'Удалить аккаунт'}
            variant="btn-danger-outline"
            type="submit"
            size="sm"
            disabled={!confirmed || mutation.isPending}
          />
          <Button
            text="Отмена"
            variant="btn-outline"
            type="button"
            size="sm"
            disabled={mutation.isPending}
            onClick={onClose}
          />
        </div>
      </form>
    </Modal>
  )
}

async function updateProfile(path: string, method: string, body: object) {
  const { token } = await getCsrf()
  const response = await fetch(path, {
    method,
    headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': token },
    body: JSON.stringify(body),
  })
  if (response.status === 403 && (method === 'DELETE' || path.endsWith('/password'))) {
    throw new Error('Проверьте текущий пароль и повторите.')
  }
  if (response.status === 429) {
    throw new Error('Слишком много попыток. Повторите через минуту.')
  }
  if (!response.ok) {
    throw new Error('Не удалось сохранить изменения.')
  }
}
