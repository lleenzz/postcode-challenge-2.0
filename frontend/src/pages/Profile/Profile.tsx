import PlaceholderPage from '../shared/PlaceholderPage/PlaceholderPage'
import './Profile.scss'
export const profileLinks = [
  { to: '/profile', label: 'Обзор' }, { to: '/profile/subscription', label: 'Подписка' }, { to: '/profile/benefits', label: 'Бонусы' },
  { to: '/profile/history', label: 'История' }, { to: '/profile/payments', label: 'Платежи' }, { to: '/profile/settings', label: 'Настройки' },
]
export default function Profile() { return <PlaceholderPage area="personal" links={profileLinks} title="Личный кабинет" description="Здесь появятся статус подписки, доступные бонусы и история использования." /> }
