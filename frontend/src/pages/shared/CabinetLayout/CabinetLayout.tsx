import { useId, useRef, useState, type ReactNode } from 'react'
import { Link, NavLink, Outlet, useLocation } from 'react-router-dom'
import Header from '../../../components/Header/Header'
import './CabinetLayout.scss'

export interface CabinetLink {
  to: string
  label: string
}

interface CabinetLayoutProps {
  title: string
  links: CabinetLink[]
  support?: ReactNode
}

export default function CabinetLayout({ title, links, support }: CabinetLayoutProps) {
  const { pathname, key } = useLocation()
  const navId = useId()
  const toggle = useRef<HTMLButtonElement>(null)
  const [openAt, setOpenAt] = useState<string>()
  const open = openAt === key
  const current = links.find(link => link.to === pathname)
  const business = pathname.startsWith('/business')

  function closeMenu() {
    setOpenAt(undefined)
    if (toggle.current?.getClientRects().length) toggle.current.focus()
  }

  return (
    <div className="cabinet-layout">
      <Header />
      <div className="cabinet-layout__body">
        <aside className="cabinet-layout__sidebar" aria-label={`${title}: навигация`}>
          <p className="cabinet-layout__title">{title}</p>
          <button ref={toggle} type="button" className="cabinet-layout__toggle" aria-expanded={open} aria-controls={navId}
            onClick={() => setOpenAt(open ? undefined : key)}>
            <span>Разделы кабинета</span>
            {current && <small>{current.label}</small>}
          </button>
          <nav id={navId} className="cabinet-layout__nav" aria-label={title} data-open={open}>
            {links.map((link) => (
              <NavLink key={link.to} to={link.to} onClick={closeMenu} end={link.to === '/profile' || link.to === '/business'}>
                {link.label}
              </NavLink>
            ))}
            <Link className="cabinet-layout__switch" to={business ? '/profile' : '/business'} onClick={closeMenu}>
              {business ? 'В личный кабинет' : 'В корпоративный кабинет'}
            </Link>
          </nav>
          {support && <div className="cabinet-layout__support">{support}</div>}
        </aside>
        <main className="cabinet-layout__content" aria-label={title}>
          <Outlet />
        </main>
      </div>
    </div>
  )
}
