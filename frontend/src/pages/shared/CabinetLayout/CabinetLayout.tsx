import type { ReactNode } from 'react'
import { NavLink, Outlet } from 'react-router-dom'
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
  return (
    <main className="cabinet-layout">
      <Header />
      <div className="cabinet-layout__body">
        <aside className="cabinet-layout__sidebar" aria-label={`${title}: навигация`}>
          <p className="cabinet-layout__title">{title}</p>
          <nav className="cabinet-layout__nav">
            {links.map((link) => (
              <NavLink key={link.to} to={link.to} end={link.to === '/profile' || link.to === '/business'}>
                {link.label}
              </NavLink>
            ))}
          </nav>
          {support && <div className="cabinet-layout__support">{support}</div>}
        </aside>
        <section className="cabinet-layout__content" aria-label={title}>
          <Outlet />
        </section>
      </div>
    </main>
  )
}
