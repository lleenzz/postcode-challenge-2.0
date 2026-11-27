import { useQuery } from '@tanstack/react-query'
import Header from '../../components/Header/Header'
import { AuthError } from '../../api/auth'
import { loadMetrics } from '../../api/demand'
import './Landing.scss'

const labels: Record<string, string> = {
  landing_view: 'Просмотр лендинга',
  calc_used: 'Использование калькулятора',
  plan_select: 'Выбор тарифа',
  cta_click: 'Нажатие кнопки действия',
  preorder_submit: 'Предзапись',
  trial_start: 'Начало пробного периода',
  subscribe: 'Платная демо-подписка',
  activate_bonus: 'Активация бонуса',
  pause: 'Пауза',
  cancel: 'Отмена',
}

export default function DemandMetrics() {
  const report = useQuery({ queryKey: ['demand-metrics'], queryFn: ({ signal }) => loadMetrics(signal), retry: false })
  const rows = report.data?.items ?? []
  const counts = new Map(rows.map(row => [row.variant + row.event, row]))
  return <>
    <Header />
    <main className="landing-document">
      <h1>Метрики спроса</h1>
      {report.isPending && <p role="status">Загружаем отчёт…</p>}
      {report.isError && <p role="alert">
        {report.error instanceof AuthError && report.error.status === 403 ? 'Отчёт доступен администратору платформы.'
          : <>Не удалось загрузить отчёт. <button type="button" onClick={() => void report.refetch()}>Повторить</button></>}
      </p>}
      {report.data && <>
        <p>Конверсия шага — доля визитов варианта, на которых он завершён. Шаги могут выполняться в разном порядке. События без визита показаны количеством.</p>
        <p><a className="btn btn-outline" href="/api/admin/demand?format=csv" download>Скачать CSV</a></p>
        {!rows.some(row => row.count > 0) && <p className="landing-document__notice" role="status">Событий пока нет.</p>}
        <div className="landing-document__table" tabIndex={0} role="region" aria-label="A/B-сравнение конверсий">
          <table>
            <caption>Воронка по вариантам цены Стандарта</caption>
            <thead><tr><th scope="col">Шаг</th><th scope="col">Вариант A</th><th scope="col">Вариант B</th><th scope="col">Без визита</th></tr></thead>
            <tbody>{Object.entries(labels).map(([event, label]) => <tr key={event}>
              <th scope="row">{label}</th>
              {['A', 'B', 'unattributed'].map(variant => {
                const row = counts.get(variant + event)
                return <td key={variant}>{row?.count ?? 0}{row?.conversion_percent != null && ` · ${row.conversion_percent.toLocaleString('ru-RU', { maximumFractionDigits: 1 })}%`}</td>
              })}
            </tr>)}</tbody>
          </table>
        </div>
      </>}
    </main>
  </>
}
