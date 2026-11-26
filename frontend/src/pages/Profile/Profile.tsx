import { useNavigate } from 'react-router-dom'
import Button from '../../components/Button/Button'
import CabinetLayout from '../shared/CabinetLayout/CabinetLayout'
import './Profile.scss'
export const profileLinks = [
  { to: '/profile', label: 'Обзор' }, { to: '/profile/subscription', label: 'Подписка' }, { to: '/profile/benefits', label: 'Бонусы' },
  { to: '/profile/cashback', label: 'Кэшбэк' },
  { to: '/profile/history', label: 'История' }, { to: '/profile/payments', label: 'Платежи' }, { to: '/profile/settings', label: 'Настройки' },
]
export default function Profile() {
  const navigate = useNavigate()
  return <CabinetLayout title="Личный кабинет" links={profileLinks} support={<Button text="Горячая линия" variant="btn-outline" size="sm" onClick={() => navigate('/profile/settings#support')} />} />
}
