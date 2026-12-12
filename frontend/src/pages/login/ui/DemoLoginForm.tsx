import { useState } from 'react'
import type { FormEvent } from 'react'

import { ChevronDown, LockKeyhole } from 'lucide-react'
import { useNavigate } from 'react-router'
import { useQueryClient } from '@tanstack/react-query'

import { getDemoHomePath, useDemoSessionStore } from '@/entities/session'

import { useSearchNavigationStore } from '@/entities/discovery'

import type { Role } from '@/entities/session'

import { Button } from '@/shared/ui/button'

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

export function DemoLoginForm() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()

  const currentRole = useDemoSessionStore((state) => state.role)

  const login = useDemoSessionStore((state) => state.login)

  const [role, setRole] = useState<Role>(currentRole ?? 'student')

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()

    queryClient.clear()

    useSearchNavigationStore.getState().resetSearch()

    login(role)

    navigate(getDemoHomePath(role), {
      replace: true,
    })
  }

  return (
    <form onSubmit={handleSubmit} className="flex flex-col gap-4">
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

      <Button type="submit" size="lg" className="w-full font-extrabold">
        <LockKeyhole size={18} />
        Войти через МИРЭА
      </Button>
    </form>
  )
}
