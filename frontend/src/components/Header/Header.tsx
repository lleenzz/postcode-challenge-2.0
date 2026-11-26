import { useQuery } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { NavLink, Link, useNavigate } from 'react-router-dom'
import { loadSession } from '../../api/auth'
import Button from '../Button/Button'
import Logo from '../Logo/Logo'
import './Header.scss'

const links = [
  { to: '/', label: 'Главная', end: true },
  { to: '/calculator', label: 'Калькулятор' },
]

export default function Header() {
  const navigate = useNavigate()
  const session = useQuery({ queryKey: ['session'], queryFn: ({ signal }) => loadSession(signal), retry: false })
  const [isScrolled, setIsScrolled] = useState(false)

  useEffect(() => {
    const updateHeader = () => setIsScrolled(window.scrollY > 0)
    updateHeader()
    window.addEventListener('scroll', updateHeader, { passive: true })
    return () => window.removeEventListener('scroll', updateHeader)
  }, [])

  return (
    <header className={`app-header${isScrolled ? ' is-scrolled' : ''}`}>
      <Link className="app-header__brand" to="/" aria-label="Почта России | Премиум — главная">
        <Logo />
      </Link>
      <div className="app-header__controls">
        <nav className="app-header__nav" aria-label="Основная навигация">
          {links.map((link) => <NavLink key={link.to} to={link.to} end={link.end}>{link.label}</NavLink>)}
          {session.data?.role === "platform_admin" && <NavLink to="/admin/demand">Метрики</NavLink>}
        </nav>
        <div className="app-header__action">
          {!session.isPending && session.data
            ? <Button text="Личный кабинет" variant="btn-outline" size="sm" onClick={() => navigate('/profile')} />
            : <Button text="Войти" variant="btn-outline" size="sm" onClick={() => navigate('/auth/login')} />}
        </div>
      </div>
    </header>
  )
}
