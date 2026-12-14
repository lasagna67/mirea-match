import { useEffect } from 'react'
import { Link, Navigate, Outlet } from 'react-router'

import { bootstrapSession, useSessionStore } from '@/entities/session'
import { Button } from '@/shared/ui/button'
import { PageLoader } from '@/shared/ui/page-loader'

import { OnboardingLayout } from '@/shared/ui/onboarding-layout'

import { SessionLogout } from './SessionLogout'

import type { components } from '@/shared/api'

export function SessionBootstrap() {
  const status = useSessionStore((state) => state.status)

  useEffect(() => {
    void bootstrapSession()
  }, [])

  if (status === 'initializing') {
    return <PageLoader />
  }

  if (status === 'unavailable') {
    return (
      <main className="grid min-h-dvh place-items-center bg-background p-6 text-center">
        <div className="max-w-sm space-y-4">
          <h1 className="text-xl font-extrabold">Сервис временно недоступен</h1>
          <p role="status" className="text-sm text-secondary">
            Не удалось проверить сессию. Повторите попытку.
          </p>
          <Button onClick={() => void bootstrapSession()}>Повторить</Button>
          <SessionLogout />
        </div>
      </main>
    )
  }

  return <Outlet />
}

export function AuthGuard() {
  const authenticated = useSessionStore((state) => state.status === 'authenticated')
  return authenticated ? <Outlet /> : <Navigate to="/login" replace />
}

export function GuestGuard() {
  const authenticated = useSessionStore((state) => state.status === 'authenticated')
  return authenticated ? <Navigate to="/" replace /> : <Outlet />
}

export function SessionHome() {
  const account = useSessionStore((state) => state.account)
  const home = account?.role === 'STUDENT' ? '/search' : '/events'
  return <Navigate to={account?.profileState === 'INCOMPLETE' ? '/onboarding' : home} replace />
}

export function SessionProfileGuard({ onboarding = false }: { onboarding?: boolean }) {
  const profileState = useSessionStore((state) => state.account?.profileState)
  if (onboarding && profileState === 'COMPLETE') {
    return <Navigate to="/" replace />
  }
  if (!onboarding && profileState === 'INCOMPLETE') {
    return <Navigate to="/onboarding" replace />
  }
  return <Outlet />
}

export function SessionOnboardingLayout() {
  const account = useSessionStore((state) => state.account)
  if (!account) return null

  return (
    <OnboardingLayout
      accountAction={
        <Link to="/profile" className="rounded-button px-3 py-2 font-semibold text-primary">
          Профиль
        </Link>
      }
    >
      <Outlet key={account.userId} />
    </OnboardingLayout>
  )
}

export function EventProfileGuard() {
  const role = useSessionStore((state) => state.account?.role)
  return role === 'TEACHER' || role === 'ADMIN' ? <Outlet /> : <SessionProfileGuard />
}

export function RoleGuard({ roles }: { roles: readonly components['schemas']['Role'][] }) {
  const role = useSessionStore((state) => state.account?.role)
  if (!role || !roles.includes(role)) {
    return (
      <section className="space-y-2 p-6">
        <h1 className="text-xl font-extrabold">Доступ запрещён</h1>
        <p className="text-sm text-secondary">
          У вашей учётной записи нет доступа к этому разделу.
        </p>
      </section>
    )
  }
  return <Outlet />
}
