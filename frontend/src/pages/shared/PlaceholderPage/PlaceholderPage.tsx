import { useEffect, useState, type ReactNode } from 'react'
import { Link, NavLink, useNavigate } from 'react-router-dom'
import Button from '../../../components/Button/Button'
import './PlaceholderPage.scss'

export interface PageLink {
  to: string
  label: string
}

interface PlaceholderPageProps {
  area: 'public' | 'personal' | 'business'
  title: string
  description: string
  links?: PageLink[]
  children?: ReactNode
}

const publicLinks: PageLink[] = [
  { to: '/', label: 'Главная' },
  { to: '/calculator', label: 'Калькулятор' },
  { to: '/auth/login', label: 'Войти' },
]

export default function PlaceholderPage({ area, title, description, links = [], children }: PlaceholderPageProps) {
  const navigation = area === 'public' ? publicLinks : links
  const navigate = useNavigate()
  const [isScrolled, setIsScrolled] = useState(false)

  useEffect(() => {
    const updateHeader = () => setIsScrolled(window.scrollY > 0)
    updateHeader()
    window.addEventListener('scroll', updateHeader, { passive: true })
    return () => window.removeEventListener('scroll', updateHeader)
  }, [])

  return (
    <main className="placeholder-page">
      <header className={`placeholder-page__header${isScrolled ? ' is-scrolled' : ''}`}>
        <Link className="placeholder-page__brand" to="/">Почта Премиум</Link>
        <nav className="placeholder-page__nav" aria-label="Основная навигация">
          {navigation.map((link) => (
            <NavLink key={link.to} to={link.to} className={({ isActive }) => isActive ? 'is-active' : undefined}>
              {link.label}
            </NavLink>
          ))}
        </nav>
      </header>
      <section className="placeholder-page__content container">
        <p className={`placeholder-page__eyebrow${area === 'personal' ? ' placeholder-page__eyebrow--personal' : ''}`}>
          {area === 'business' ? 'Корпоративный кабинет' : area === 'personal' ? 'Личный кабинет' : 'Почта Премиум'}
        </p>
        <h1>{title}</h1>
        <p className="placeholder-page__description">{description}</p>
        {children ?? (
          <div className="placeholder-page__notice" role="status">
            Этот раздел подготовлен для следующего этапа разработки. Данные и действия появятся после реализации соответствующего API.
          </div>
        )}
        {area === 'public' && (
          <div className="placeholder-page__actions">
            <Button text="Создать аккаунт" variant="btn-blue" onClick={() => navigate('/auth/register')} />
            <Button text="Войти" variant="btn-outline" onClick={() => navigate('/auth/login')} />
          </div>
        )}
      </section>
    </main>
  )
}
