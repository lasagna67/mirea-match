import { useState } from 'react'

import { logoutSession, useSessionStore } from '@/entities/session'
import { useSearchNavigationStore } from '@/entities/discovery'
import { Button } from '@/shared/ui/button'

export function SessionLogout() {
  const loggingOut = useSessionStore((state) => state.loggingOut)
  const [logoutFailed, setLogoutFailed] = useState(false)

  async function logout() {
    setLogoutFailed(false)
    try {
      await logoutSession()
      useSearchNavigationStore.getState().resetSearch()
    } catch {
      setLogoutFailed(true)
    }
  }

  return (
    <div className="space-y-2">
      <Button variant="secondary" loading={loggingOut} onClick={() => void logout()}>
        Выйти из аккаунта
      </Button>
      {logoutFailed && (
        <p role="alert" className="text-sm text-error">
          Сервер не подтвердил выход. Повторите попытку.
        </p>
      )}
    </div>
  )
}
