import { env } from '@/shared/config/env'

import { DemoLoginForm } from './DemoLoginForm'
import { LoginForm } from './LoginForm'
import { LoginHero } from './LoginHero'

export function LoginPage() {
  return (
    <main className="flex min-h-dvh flex-col bg-background pt-[env(safe-area-inset-top)] md:grid md:grid-cols-[1.05fr_0.95fr]">
      <LoginHero />

      <section className="flex flex-1 items-start justify-center pt-6 pr-[max(1.25rem,env(safe-area-inset-right))] pb-[max(2.5rem,env(safe-area-inset-bottom))] pl-[max(1.25rem,env(safe-area-inset-left))] md:items-center md:px-8 md:py-10">
        <div className="w-full max-w-[460px]">
          <div className="mb-7 space-y-3 lg:mb-9">
            <h2 className="text-2xl font-extrabold tracking-tight text-foreground md:text-[36px] md:leading-tight lg:text-[42px]">
              Вход через МИРЭА
            </h2>

            <p className="text-base leading-relaxed text-secondary lg:text-lg">
              Используйте университетскую учётную запись.
            </p>
          </div>
          {import.meta.env.DEV && env.enableMocks ? <DemoLoginForm /> : <LoginForm />}
        </div>
      </section>
    </main>
  )
}
