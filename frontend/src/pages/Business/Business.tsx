import CabinetLayout from '../shared/CabinetLayout/CabinetLayout'
import './Business.scss'
export const businessLinks = [
  { to: '/business', label: 'Обзор' }, { to: '/business/subscription', label: 'Тариф' }, { to: '/business/company', label: 'Компания' },
  { to: '/business/employees', label: 'Сотрудники' }, { to: '/business/limits', label: 'Лимиты' }, { to: '/business/invoices', label: 'Счета' },
  { to: '/business/reports', label: 'Отчёты' }, { to: '/business/settings', label: 'Настройки' },
]
export default function Business() { return <CabinetLayout title="Корпоративный кабинет" links={businessLinks} /> }
