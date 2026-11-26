import { CompanyFinance, CompanyKeys } from '../Finance'
import './Settings.scss'

export default function Settings() {
  return <CompanyFinance title="Ключи корпоративного API" admin>{(path, user) => <CompanyKeys key={`${user}:${path}`} path={path} user={user} />}</CompanyFinance>
}
