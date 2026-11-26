import { CompanyFinance, InvoiceList } from '../Finance'
import './Invoices.scss'

export default function Invoices() {
  return <CompanyFinance title="Счета">{(path, user) => <InvoiceList key={`${user}:${path}`} path={path} user={user} />}</CompanyFinance>
}
