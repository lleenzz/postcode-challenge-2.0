import { Link } from 'react-router-dom'
import Header from '../../components/Header/Header'
import './NotFound.scss'

export default function NotFound() {
  return <>
    <Header />
    <main className="not-found">
      <div className="not-found__card">
        <p className="text-caption text-secondary">Ошибка 404</p>
        <h1>Страница не найдена</h1>
        <Link className="btn btn-blue" to="/">На главную</Link>
      </div>
    </main>
  </>
}
