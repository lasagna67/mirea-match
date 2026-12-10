import { useState } from 'react'
import type { FormEvent } from 'react'

import { ChevronDown, LockKeyhole } from 'lucide-react'
import { useNavigate } from 'react-router'
import { useQueryClient } from '@tanstack/react-query'

import { getDemoHomePath, useDemoSessionStore } from '@/entities/session'

import { useSearchNavigationStore } from '@/entities/discovery'

import type { Role } from '@/entities/session'

import { env } from '@/shared/config/env'
import { Button } from '@/shared/ui/button'

import { LoginHero } from './LoginHero'

const roles: { value: Role; label: string }[] = [
  {
    value: 'student',
    label: 'Студент',
  },
  {
    value: 'teacher',
    label: 'Преподаватель',
  },
  {
    value: 'admin',
    label: 'Администратор',
  },
]

export function LoginPage() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()

  const currentRole = useDemoSessionStore((state) => state.role)

  const login = useDemoSessionStore((state) => state.login)

  const [role, setRole] = useState<Role>(currentRole ?? 'student')

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()

    if (!env.enableMocks) {
      return
    }

    queryClient.clear()

    useSearchNavigationStore.getState().resetSearch()

    login(role)

    navigate(getDemoHomePath(role), {
      replace: true,
    })
  }

  return (
    <main className="flex min-h-dvh flex-col bg-background md:grid md:grid-cols-[1.05fr_0.95fr]">
      <LoginHero />

      <section className="flex flex-1 items-start justify-center px-5 pt-6 pb-10 md:items-center md:px-8 md:py-10">
        <div className="w-full max-w-[412px]">
          <div className="mb-6 space-y-2">
            <h2 className="text-xl font-extrabold tracking-tight text-foreground md:text-[34px] md:leading-tight">
              Вход через МИРЭА
            </h2>

            <p className="text-sm leading-relaxed text-secondary md:text-base">
              Используйте университетскую учётную запись.
            </p>
          </div>

          <form onSubmit={handleSubmit} className="flex flex-col gap-4">
            {env.enableMocks && (
              <div className="flex flex-col gap-2">
                <label htmlFor="demo-role" className="text-sm font-bold text-foreground">
                  Демоаккаунт
                </label>

                <div className="relative">
                  <select
                    id="demo-role"
                    value={role}
                    onChange={(event) => setRole(event.target.value as Role)}
                    className="h-12 w-full appearance-none rounded-button border border-input-border bg-surface px-3 pr-10 text-base text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/10"
                  >
                    {roles.map(({ value, label }) => (
                      <option key={value} value={value}>
                        {label}
                      </option>
                    ))}
                  </select>

                  <ChevronDown
                    size={18}
                    aria-hidden="true"
                    className="pointer-events-none absolute top-1/2 right-3 -translate-y-1/2 text-secondary"
                  />
                </div>
              </div>
            )}

            <Button
              type="submit"
              size="lg"
              disabled={!env.enableMocks}
              className="w-full font-extrabold"
            >
              <LockKeyhole size={18} />
              Войти через МИРЭА
            </Button>

            <p className="text-xs leading-relaxed text-muted">
              {env.enableMocks
                ? 'Выбор роли виден в демоверсии. При подключении SSO доступ будет зависеть от прав университетского аккаунта.'
                : 'Авторизация пока недоступна.'}
            </p>
          </form>
        </div>
      </section>
    </main>
  )
}
