import { useQuery } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { NavLink, Link, useNavigate, useLocation } from 'react-router-dom'
import { Menu, X } from 'lucide-react'
import { loadSession } from '../../api/auth'
import Button from '../Button/Button'
import Logo from '../Logo/Logo'
import './Header.scss'

const links = [
  { to: '/', label: 'Главная', end: true },
  { to: '/calculator', label: 'Калькулятор' },
  { to: '/business', label: 'Для бизнеса' },
]

export default function Header() {
  const navigate = useNavigate()
  const location = useLocation()
  const session = useQuery({ queryKey: ['session'], queryFn: ({ signal }) => loadSession(signal), retry: false })
  const [isScrolled, setIsScrolled] = useState(false)
  const [mobileOpen, setMobileOpen] = useState(false)

  const isInProfile = location.pathname.startsWith('/profile')

  useEffect(() => {
    const updateHeader = () => setIsScrolled(window.scrollY > 0)
    updateHeader()
    window.addEventListener('scroll', updateHeader, { passive: true })
    return () => window.removeEventListener('scroll', updateHeader)
  }, [])

  useEffect(() => {
    setMobileOpen(false)
  }, [location.pathname])

  return (
    <header className={`app-header${isScrolled ? ' is-scrolled' : ''}`}>
      <div className="app-header__container">
        <Link className="app-header__brand" to="/" aria-label="Почта России | Премиум — главная">
          <Logo />
        </Link>

        <nav className="app-header__nav" aria-label="Основная навигация">
          {links.map((link) => (
            <NavLink
              key={link.to}
              to={link.to}
              end={link.end}
              className={({ isActive }) => `app-header__link${isActive ? ' is-active' : ''}`}
            >
              {link.label}
            </NavLink>
          ))}
          {session.data?.role === 'platform_admin' && (
            <NavLink
              to="/admin/demand"
              className={({ isActive }) => `app-header__link${isActive ? ' is-active' : ''}`}
            >
              Метрики
            </NavLink>
          )}
        </nav>

        <div className="app-header__actions">
          {!session.isPending && session.data ? (
            <Button
              text="Личный кабинет"
              variant={isInProfile ? 'btn-blue' : 'btn-outline'}
              size="sm"
              onClick={() => navigate('/profile')}
            />
          ) : (
            <Button
              text="Войти"
              variant="btn-blue"
              size="sm"
              onClick={() => navigate('/auth/login')}
            />
          )}

          <button
            type="button"
            className="app-header__burger"
            onClick={() => setMobileOpen((prev) => !prev)}
            aria-expanded={mobileOpen}
            aria-label={mobileOpen ? 'Закрыть меню' : 'Открыть меню'}
          >
            {mobileOpen ? <X size={22} /> : <Menu size={22} />}
          </button>
        </div>
      </div>

      {mobileOpen && (
        <div className="app-header__mobile-menu">
          <nav className="app-header__mobile-nav" aria-label="Мобильная навигация">
            {links.map((link) => (
              <NavLink
                key={link.to}
                to={link.to}
                end={link.end}
                className={({ isActive }) => `app-header__mobile-link${isActive ? ' is-active' : ''}`}
                onClick={() => setMobileOpen(false)}
              >
                {link.label}
              </NavLink>
            ))}
            {session.data?.role === 'platform_admin' && (
              <NavLink
                to="/admin/demand"
                className={({ isActive }) => `app-header__mobile-link${isActive ? ' is-active' : ''}`}
                onClick={() => setMobileOpen(false)}
              >
                Метрики
              </NavLink>
            )}
          </nav>
          <div className="app-header__mobile-action">
            {!session.isPending && session.data ? (
              <Button
                text="Личный кабинет"
                variant="btn-blue"
                size="sm"
                onClick={() => {
                  setMobileOpen(false)
                  navigate('/profile')
                }}
              />
            ) : (
              <Button
                text="Войти"
                variant="btn-blue"
                size="sm"
                onClick={() => {
                  setMobileOpen(false)
                  navigate('/auth/login')
                }}
              />
            )}
          </div>
        </div>
      )}
    </header>
  )
}
