import { Moon, Sun } from 'lucide-react'
import type { ReactNode } from 'react'

import { useThemeStore } from '@/shared/model/theme.store'
import { Brand } from '@/shared/ui/brand'
import { Button } from '@/shared/ui/button'

export function OnboardingLayout({
  accountAction,
  children,
}: {
  accountAction: ReactNode
  children: ReactNode
}) {
  const theme = useThemeStore((state) => state.theme)
  const toggleTheme = useThemeStore((state) => state.toggleTheme)

  return (
    <main className="min-h-dvh bg-background pt-[env(safe-area-inset-top)] md:bg-surface">
      <header className="border-b border-border bg-background">
        <div className="mx-auto flex max-w-[1120px] flex-wrap items-center justify-between gap-2 px-4 py-3 md:px-8">
          <Brand />
          <div className="flex items-center gap-1">
            <Button
              variant="ghost"
              aria-label="Тёмная тема"
              aria-pressed={theme === 'dark'}
              onClick={toggleTheme}
              className="size-11 p-0 lg:h-11"
            >
              {theme === 'dark' ? (
                <Sun size={20} aria-hidden="true" />
              ) : (
                <Moon size={20} aria-hidden="true" />
              )}
            </Button>
            {accountAction}
          </div>
        </div>
      </header>
      <div className="mx-auto max-w-[1120px] space-y-6 px-4 pt-6 pb-[max(2rem,env(safe-area-inset-bottom))] md:px-8 md:pt-10">
        <div className="space-y-2">
          <p className="text-xs font-extrabold tracking-widest text-primary uppercase">
            Создание анкеты
          </p>
          <h1 className="text-[34px] leading-tight font-extrabold tracking-tight md:text-5xl">
            Расскажи о себе
          </h1>
          <p className="max-w-xl text-sm leading-relaxed text-secondary md:text-base">
            Заполни анкету, чтобы находить друзей и единомышленников в МИРЭА.
          </p>
        </div>
        {children}
      </div>
    </main>
  )
}
