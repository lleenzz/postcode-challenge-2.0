import { CreditCard, Gift, History, LayoutDashboard, Settings } from 'lucide-react'
import CabinetLayout, { type CabinetLink } from '../shared/CabinetLayout/CabinetLayout'
import './Profile.scss'

export const profileLinks: CabinetLink[] = [
  {
    to: '/profile',
    label: 'Обзор',
    icon: <LayoutDashboard size={18} aria-hidden="true" />,
  },
  {
    to: '/profile/subscription',
    label: 'Подписка',
    matchPaths: ['/profile/subscription', '/profile/subscription/versioned'],
    icon: <CreditCard size={18} aria-hidden="true" />,
  },
  {
    to: '/profile/bonuses',
    label: 'Выгода и кэшбэк',
    matchPaths: ['/profile/bonuses', '/profile/benefits', '/profile/cashback'],
    icon: <Gift size={18} aria-hidden="true" />,
  },
  {
    to: '/profile/history',
    label: 'История и платежи',
    matchPaths: ['/profile/history', '/profile/payments'],
    icon: <History size={18} aria-hidden="true" />,
  },
  {
    to: '/profile/settings',
    label: 'Настройки',
    icon: <Settings size={18} aria-hidden="true" />,
  },
]

export default function Profile() {
  return <CabinetLayout title="Личный кабинет" links={profileLinks} />
}
