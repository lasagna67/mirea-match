import { useNavigate } from 'react-router'

import { useOwnProfile } from '@/entities/profile'
import { useDemoSessionStore } from '@/entities/session'
import { OwnProfileForm } from '@/features/edit-profile'
import { Button } from '@/shared/ui/button'
import { OnboardingLayout } from '@/shared/ui/onboarding-layout'

export function OnboardingPage() {
  const navigate = useNavigate()
  const role = useDemoSessionStore((state) => state.role)
  const logout = useDemoSessionStore((state) => state.logout)
  const profile = useOwnProfile(role)

  return (
    <OnboardingLayout
      accountAction={
        <Button size="sm" variant="ghost" onClick={logout}>
          Сменить аккаунт
        </Button>
      }
    >
      {profile.isError && <p role="alert">{profile.error.message}</p>}
      {profile.isPending && <p role="status">Загрузка анкеты…</p>}
      {profile.data && role && (
        <OwnProfileForm
          key={profile.data.userId}
          profile={profile.data}
          userId={profile.data.userId}
          demoRole={role}
          onboarding
          onSaved={() => void navigate('/search', { replace: true })}
        />
      )}
    </OnboardingLayout>
  )
}
