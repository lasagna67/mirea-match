import { Link, useNavigate, useOutletContext } from 'react-router'

import type { Profile } from '@/entities/profile'

import { EditProfileForm } from '@/features/edit-profile'

import { Brand } from '@/shared/ui/brand'

export function OnboardingPage() {
  const navigate = useNavigate()

  const profile = useOutletContext<Profile>()

  function handleSaved() {
    navigate('/search', {
      replace: true,
    })
  }

  return (
    <main className="min-h-dvh bg-background md:bg-surface">
      <header className="border-b border-border bg-background">
        <div className="mx-auto flex max-w-[1100px] items-center justify-between gap-3 px-5 py-5 md:px-8">
          <Brand />

          <Link
            to="/login"
            className="text-xs font-medium text-muted hover:text-primary md:text-sm"
          >
            Сменить аккаунт
          </Link>
        </div>
      </header>

      <div className="mx-auto max-w-[1100px] space-y-6 px-5 py-6 md:px-8 md:py-10">
        <section className="space-y-3">
          <p className="text-xs font-extrabold tracking-widest text-primary uppercase">
            Создание анкеты
          </p>

          <h1 className="text-[34px] leading-tight font-extrabold tracking-tight text-foreground md:text-5xl">
            Расскажи о себе
          </h1>

          <p className="max-w-xl text-sm leading-relaxed text-secondary md:text-base">
            Заполни анкету, чтобы находить друзей и единомышленников в МИРЭА.
          </p>
        </section>

        <EditProfileForm
          key={profile.userId}
          profile={profile}
          mode="onboarding"
          onSaved={handleSaved}
        />
      </div>
    </main>
  )
}
