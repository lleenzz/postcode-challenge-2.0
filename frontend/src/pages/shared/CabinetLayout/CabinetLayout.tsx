import type { ReactNode } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { LogOut } from 'lucide-react'
import { Link, NavLink, Outlet, useLocation, useNavigate } from 'react-router-dom'
import { logout } from '../../../api/auth'
import Header from '../../../components/Header/Header'
import './CabinetLayout.scss'

export interface CabinetLink {
  to: string
  label: string
  matchPaths?: string[]
  icon?: ReactNode
}

interface CabinetLayoutProps {
  title: string
  links: CabinetLink[]
  support?: ReactNode
}

export default function CabinetLayout({ title, links, support }: CabinetLayoutProps) {
  const { pathname } = useLocation()
  const navigate = useNavigate()
  const client = useQueryClient()
  const business = pathname.startsWith('/business')

  const signOut = useMutation({
    mutationFn: logout,
    onSuccess: () => {
      client.setQueryData(['session'], null)
      navigate('/auth/login', { replace: true })
    },
  })

  return (
    <div className="cabinet-layout">
      <Header />
      <div className="cabinet-layout__body">
        <aside className="cabinet-layout__sidebar" aria-label={`${title}: навигация`}>
          <div className="cabinet-layout__sidebar-top">
            <p className="cabinet-layout__title">{title}</p>
            <nav className="cabinet-layout__nav" aria-label={title}>
              {links.map((link) => {
                const isRoot = link.to === '/profile' || link.to === '/business'
                const matchedExtra = link.matchPaths?.some(
                  (prefix) => pathname === prefix || pathname.startsWith(`${prefix}/`),
                )

                return (
                  <NavLink
                    key={link.to}
                    to={link.to}
                    end={isRoot}
                    className={({ isActive }) =>
                      `cabinet-layout__link${isActive || matchedExtra ? ' active' : ''}`
                    }
                  >
                    {link.icon && <span className="cabinet-layout__link-icon">{link.icon}</span>}
                    <span>{link.label}</span>
                  </NavLink>
                )
              })}
              {business && (
                <Link className="cabinet-layout__switch" to="/profile">
                  В личный кабинет
                </Link>
              )}
            </nav>
            {support && <div className="cabinet-layout__support">{support}</div>}
          </div>

          <div className="cabinet-layout__sidebar-footer">
            <button
              type="button"
              className="cabinet-layout__logout"
              disabled={signOut.isPending}
              onClick={() => signOut.mutate()}
            >
              <LogOut size={16} aria-hidden="true" />
              <span>{signOut.isPending ? 'Выходим…' : 'Выйти'}</span>
            </button>
          </div>
        </aside>
        <main className="cabinet-layout__content" aria-label={title}>
          <div className="cabinet-layout__inner">
            <Outlet />
          </div>
        </main>
      </div>
    </div>
  )
}
