import type { ReactNode } from 'react'
import { useNavigate } from 'react-router-dom'
import Button from '../../../components/Button/Button'
import Header from '../../../components/Header/Header'
import './PlaceholderPage.scss'

interface PlaceholderPageProps {
  area: 'public' | 'personal' | 'business'
  title: string
  description: string
  children?: ReactNode
}

export default function PlaceholderPage({ area, title, description, children }: PlaceholderPageProps) {
  const navigate = useNavigate()

  return (
    <main className="placeholder-page">
      <Header />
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
