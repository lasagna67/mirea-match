import { useNavigate } from 'react-router'

import { AvatarEditor } from '@/features/edit-avatar'
import { OwnProfileForm } from '@/features/edit-profile'
import { useOwnProfile } from '@/entities/profile'
import { useSessionStore } from '@/entities/session'
import { Button } from '@/shared/ui/button'
import { PageHeader } from '@/shared/ui/page-header'

export function OwnProfileEditPage({ onboarding = false }: { onboarding?: boolean }) {
  const account = useSessionStore((state) => state.account)
  const query = useOwnProfile()
  const navigate = useNavigate()

  return (
    <section className="min-h-full md:bg-surface">
      <PageHeader
        title={onboarding ? 'Заполнение анкеты' : 'Редактирование'}
        onBack={onboarding ? undefined : () => void navigate('/profile')}
        className="md:mx-auto md:w-full md:max-w-content md:bg-transparent md:px-8 md:py-6"
      />
      <div className="mx-auto max-w-content px-4 pb-8 md:px-8">
        {query.isPending && <p role="status">Загрузка анкеты…</p>}
        {query.isError && query.data === undefined && (
          <div className="space-y-3">
            <p role="alert" className="text-error">
              {query.error.message}
            </p>
            <Button onClick={() => void query.refetch()}>Повторить</Button>
          </div>
        )}
        {!onboarding && account && query.data && (
          <div className="mb-4 rounded-card border border-border bg-background p-5">
            <AvatarEditor
              key={account.userId}
              userId={account.userId}
              name={
                [query.data.firstName, query.data.lastName].filter(Boolean).join(' ') ||
                account.email
              }
              avatarUrl={query.data.avatarUrl}
            />
          </div>
        )}
        {account && query.data !== undefined && (
          <OwnProfileForm
            key={account.userId}
            profile={query.data}
            userId={account.userId}
            onboarding={onboarding}
            onSaved={() => void navigate(onboarding ? '/' : '/profile', { replace: true })}
          />
        )}
      </div>
    </section>
  )
}
