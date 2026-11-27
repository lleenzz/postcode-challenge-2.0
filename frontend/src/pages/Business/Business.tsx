import CabinetLayout from '../shared/CabinetLayout/CabinetLayout'
import {
  Building2,
  CreditCard,
  FileText,
  LayoutDashboard,
  Settings,
  SlidersHorizontal,
  Users,
} from 'lucide-react'
import './Business.scss'
export const businessLinks = [
  { to: '/business', label: 'Обзор', icon: <LayoutDashboard size={18} aria-hidden="true" /> },
  {
    to: '/business/subscription',
    label: 'Подписка',
    matchPaths: ['/business/subscription', '/business/subscription/versioned'],
    icon: <CreditCard size={18} aria-hidden="true" />,
  },
  { to: '/business/company', label: 'Компания', icon: <Building2 size={18} aria-hidden="true" /> },
  { to: '/business/employees', label: 'Сотрудники', icon: <Users size={18} aria-hidden="true" /> },
  { to: '/business/limits', label: 'Выгода и кэшбэк', icon: <SlidersHorizontal size={18} aria-hidden="true" /> },
  {
    to: '/business/invoices',
    label: 'История и платежи',
    matchPaths: ['/business/invoices', '/business/reports'],
    icon: <FileText size={18} aria-hidden="true" />,
  },
  { to: '/business/settings', label: 'Настройки', icon: <Settings size={18} aria-hidden="true" /> },
]
export default function Business() { return <CabinetLayout title="Корпоративный кабинет" links={businessLinks} /> }
