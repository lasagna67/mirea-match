import { useState } from 'react'
import { Link, Outlet } from 'react-router'

import { logoutSession, useSessionStore } from '@/entities/session'
import { Button } from '@/shared/ui/button'
import { Navigation } from '@/widgets/navigation'

export function SessionLayout() {
  const account = useSessionStore((state) => state.account)
  const loggingOut = useSessionStore((state) => state.loggingOut)
  const [logoutFailed, setLogoutFailed] = useState(false)

  async function logout() {
    setLogoutFailed(false)
    try {
      await logoutSession()
    } catch {
      setLogoutFailed(true)
    }
  }

  if (!account) {
    return null
  }

  const admin = account.roles.includes('ADMIN')
  const organizer = admin || account.roles.includes('TEACHER')
  const navigationRole = admin ? 'admin' : organizer ? 'teacher' : 'student'

  return (
    <div className="flex h-dvh min-w-0 flex-col overflow-hidden bg-background md:flex-row">
      <main
        id="main-content"
        className="min-h-0 min-w-0 flex-1 overflow-y-auto overscroll-y-contain pt-[env(safe-area-inset-top)]"
      >
        <header className="flex flex-wrap items-center justify-between gap-3 border-b border-border p-4">
          <p className="min-w-0 text-sm wrap-anywhere text-secondary">{account.email}</p>
          <Button variant="secondary" loading={loggingOut} onClick={() => void logout()}>
            Выйти из аккаунта
          </Button>
        </header>
        {logoutFailed && (
          <p role="alert" className="px-4 pt-3 text-sm text-error">
            Сервер не подтвердил выход. Повторите попытку.
          </p>
        )}
        <Outlet key={account.userId} />
        {organizer && (
          <div className="flex flex-wrap gap-4 px-6 pb-6 text-sm font-semibold text-primary">
            <Link to="/events/create" className="underline">
              Управление мероприятиями
            </Link>
            {admin && (
              <Link to="/reports" className="underline">
                Модерация
              </Link>
            )}
          </div>
        )}
      </main>
      <Navigation role={navigationRole} />
    </div>
  )
}
