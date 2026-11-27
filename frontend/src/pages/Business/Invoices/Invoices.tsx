import { CompanyFinance, InvoiceList } from '../Finance'
import './Invoices.scss'

export default function Invoices() {
  return <CompanyFinance title="Счета">{(path, user, canManage) => <InvoiceList key={`${user}:${path}`} path={path} user={user} canManage={canManage} />}</CompanyFinance>
}
