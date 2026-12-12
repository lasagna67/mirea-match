import { env } from '@/shared/config/env'

import { DemoLoginForm } from './DemoLoginForm'
import { LoginForm } from './LoginForm'
import { LoginHero } from './LoginHero'

export function LoginPage() {
  return (
    <main className="flex min-h-dvh flex-col bg-background pt-[env(safe-area-inset-top)] md:grid md:grid-cols-[1.05fr_0.95fr]">
      <LoginHero />

      <section className="flex flex-1 items-start justify-center pt-6 pr-[max(1.25rem,env(safe-area-inset-right))] pb-[max(2.5rem,env(safe-area-inset-bottom))] pl-[max(1.25rem,env(safe-area-inset-left))] md:items-center md:px-8 md:py-10">
        <div className="w-full max-w-[412px]">
          <div className="mb-6 space-y-2">
            <h2 className="text-xl font-extrabold tracking-tight text-foreground md:text-[34px] md:leading-tight">
              Вход через МИРЭА
            </h2>

            <p className="text-sm leading-relaxed text-secondary md:text-base">
              Используйте университетскую учётную запись.
            </p>
          </div>
          {import.meta.env.DEV && env.enableMocks ? <DemoLoginForm /> : <LoginForm />}
        </div>
      </section>
    </main>
  )
}
