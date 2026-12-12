import { useNavigate, useOutletContext } from 'react-router'

import type { Profile } from '@/entities/profile'
import { useDemoSessionStore } from '@/entities/session'
import { EditProfileForm } from '@/features/edit-profile'
import { Button } from '@/shared/ui/button'
import { OnboardingLayout } from '@/shared/ui/onboarding-layout'

export function OnboardingPage() {
  const navigate = useNavigate()
  const profile = useOutletContext<Profile>()
  const logout = useDemoSessionStore((state) => state.logout)

  return (
    <OnboardingLayout
      accountAction={
        <Button size="sm" variant="ghost" onClick={logout}>
          Сменить аккаунт
        </Button>
      }
    >
      <EditProfileForm
        key={profile.userId}
        profile={profile}
        mode="onboarding"
        onSaved={() => void navigate('/search', { replace: true })}
      />
    </OnboardingLayout>
  )
}
