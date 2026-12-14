import { useQuery } from '@tanstack/react-query'
import { Navigate, Outlet } from 'react-router'

import { profileQueries } from '@/entities/profile'
import { useDemoSessionStore } from '@/entities/session'

import { Button } from '@/shared/ui/button'

type ProfileGuardProps = {
  mode?: 'search' | 'onboarding'
}

export function ProfileGuard({ mode = 'search' }: ProfileGuardProps) {
  const role = useDemoSessionStore((state) => state.role)

  const { data: profile, isError, error, refetch } = useQuery(profileQueries.own(role))

  if (!role) {
    return <Navigate to="/login" replace />
  }

  if (mode === 'search' && role !== 'student') {
    return <Navigate to="/events" replace />
  }

  if (!profile) {
    if (isError) {
      return (
        <div className="grid min-h-full place-items-center p-6">
          <div className="w-full max-w-sm space-y-4 text-center">
            <h2 className="text-lg font-bold">Не удалось загрузить профиль</h2>

            <p className="text-sm text-error">{error.message}</p>

            <Button onClick={() => void refetch()}>Повторить</Button>
          </div>
        </div>
      )
    }

    return (
      <div role="status" className="grid min-h-48 place-items-center p-6">
        <div className="size-8 animate-spin rounded-full border-2 border-primary border-t-transparent" />

        <span className="sr-only">Проверяем профиль</span>
      </div>
    )
  }

  if (mode === 'search' && profile.state === 'INCOMPLETE') {
    return <Navigate to="/onboarding" replace />
  }
  if (mode === 'onboarding' && profile.state === 'COMPLETE') {
    return <Navigate to={role === 'student' ? '/search' : '/events'} replace />
  }

  return <Outlet context={profile} />
}
