import { useNavigate } from 'react-router-dom'
import Button from '../../components/Button/Button'
import './NotFound.scss'

export default function NotFound() {
  const navigate = useNavigate()
  return <main className="not-found container-page"><p>Ошибка 404</p><h1>Страница не найдена</h1><Button text="На главную" variant="btn-blue" onClick={() => navigate('/')} /></main>
}
