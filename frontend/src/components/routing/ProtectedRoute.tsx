import { useQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { Navigate, useLocation } from 'react-router-dom'
import { loadSession } from '../../api/auth'

interface ProtectedRouteProps { children: ReactNode }

export default function ProtectedRoute({ children }: ProtectedRouteProps) {
  const location = useLocation()
  const session = useQuery({ queryKey: ['session'], queryFn: ({ signal }) => loadSession(signal), retry: false })

  if (session.isPending) return <main className="container-page" role="status">Проверяем сессию…</main>
  if (session.isError) return <main className="container-page" role="alert">Не удалось проверить сессию. Обновите страницу и попробуйте снова.</main>
  if (!session.data) return <Navigate to={location.pathname === "/admin/demand" ? "/auth/login?return=metrics" : "/auth/login"} replace state={{ from: location }} />

  return <>{children}</>
}
