import { CompanyFinance, CompanyReport } from '../Finance'
import './Reports.scss'

export default function Reports() {
  return <CompanyFinance title="Отчёты">{(path, user) => <CompanyReport key={`${user}:${path}`} path={path} user={user} />}</CompanyFinance>
}
