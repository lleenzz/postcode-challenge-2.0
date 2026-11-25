import PlaceholderPage from '../shared/PlaceholderPage/PlaceholderPage'
import './Business.scss'
export const businessLinks = [
  { to: '/business', label: 'Обзор' }, { to: '/business/subscription', label: 'Тариф' }, { to: '/business/company', label: 'Компания' },
  { to: '/business/employees', label: 'Сотрудники' }, { to: '/business/limits', label: 'Лимиты' }, { to: '/business/invoices', label: 'Счета' },
  { to: '/business/reports', label: 'Отчёты' }, { to: '/business/settings', label: 'Настройки' },
]
export default function Business() { return <PlaceholderPage area="business" links={businessLinks} title="Корпоративный кабинет" description="Каркас кабинета компании. Доступ к данным компании появится после корпоративного API и проверки роли участника." /> }
