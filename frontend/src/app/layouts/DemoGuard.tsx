import { Navigate, Outlet } from 'react-router'

import { getDemoHomePath, useDemoSessionStore } from '@/entities/session'

import { env } from '@/shared/config/env'

export function DemoGuard() {
  const role = useDemoSessionStore((state) => state.role)

  if (!env.enableMocks || !role) {
    return <Navigate to="/login" replace />
  }

  return <Outlet />
}

export function DemoHomeRedirect() {
  const role = useDemoSessionStore((state) => state.role)

  return <Navigate to={role ? getDemoHomePath(role) : '/login'} replace />
}

export function DemoGuestGuard() {
  const role = useDemoSessionStore((state) => state.role)
  return role ? <Navigate to={getDemoHomePath(role)} replace /> : <Outlet />
}
