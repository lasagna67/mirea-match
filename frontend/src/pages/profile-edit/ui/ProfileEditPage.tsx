import { useNavigate } from 'react-router'

import { OwnProfileForm } from '@/features/edit-profile'

import { useOwnProfile } from '@/entities/profile'
import { useDemoSessionStore } from '@/entities/session'

import { PageHeader } from '@/shared/ui/page-header'
import { Button } from '@/shared/ui/button'

export function ProfileEditPage() {
  const navigate = useNavigate()

  const role = useDemoSessionStore((state) => state.role)

  const { data: profile, isPending, isError, error, refetch } = useOwnProfile(role)

  function goToProfile() {
    navigate('/profile')
  }

  return (
    <section className="min-h-full md:bg-surface">
      <PageHeader
        title="Редактирование"
        onBack={goToProfile}
        className="md:mx-auto md:w-full md:max-w-content md:bg-transparent md:px-8 md:py-6"
      />

      <div className="mx-auto max-w-content px-4 pb-8 md:px-8">
        {isPending ? (
          <div role="status" className="space-y-4">
            <div className="h-40 animate-pulse rounded-card bg-tag" />
            <div className="h-64 animate-pulse rounded-card bg-tag" />
          </div>
        ) : isError ? (
          <div className="space-y-3">
            <p className="text-error">{error.message}</p>

            <Button onClick={() => void refetch()}>Повторить</Button>
          </div>
        ) : role ? (
          <OwnProfileForm
            key={profile.userId}
            profile={profile}
            userId={profile.userId}
            onboarding={false}
            demoRole={role}
            onSaved={goToProfile}
          />
        ) : null}
      </div>
    </section>
  )
}
