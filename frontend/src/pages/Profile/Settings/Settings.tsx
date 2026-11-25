import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from 'react-router-dom'
import { logout } from '../../../api/auth'
import Button from '../../../components/Button/Button'
import CabinetSection from '../../shared/CabinetSection/CabinetSection'
import './Settings.scss'
export default function Settings() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const signOut = useMutation({ mutationFn: logout })

  const handleLogout = () => signOut.mutate(undefined, {
    onSuccess: async () => {
      await queryClient.setQueryData(['session'], null)
      navigate('/auth/login', { replace: true })
    },
  })

  return <CabinetSection title="Настройки" description="Управление профилем, согласиями и данными будет добавлено на этапе личного кабинета.">
    <div className="cabinet-section__notice" id="support"><h3>Поддержка</h3><p>Для связи с поддержкой будет добавлен отдельный сценарий. Контактные данные пока не опубликованы.</p></div>
    <div className="cabinet-section__notice"><h3>Аккаунт</h3><Button text={signOut.isPending ? 'Выходим…' : 'Выйти из аккаунта'} variant="btn-outline" disabled={signOut.isPending} onClick={handleLogout} />{signOut.isError && <p role="alert">Не удалось завершить сессию. Попробуйте ещё раз.</p>}</div>
  </CabinetSection>
}
