import type { ReactNode } from 'react'
import { ChevronLeft } from 'lucide-react'

import { cn } from '@/shared/lib/cn'

type PageHeaderProps = {
  title: ReactNode
  onBack?: () => void
  action?: ReactNode
  className?: string
}

export function PageHeader({ title, onBack, action, className }: PageHeaderProps) {
  return (
    <header
      className={cn('flex min-h-14 shrink-0 items-center gap-3 bg-background px-4 py-2', className)}
    >
      {onBack && (
        <button
          type="button"
          onClick={onBack}
          aria-label="Назад"
          className="flex size-9 shrink-0 items-center justify-center rounded-full border border-border text-foreground lg:size-11"
        >
          <ChevronLeft size={20} />
        </button>
      )}

      <h1 className="min-w-0 flex-1 text-lg font-bold text-foreground lg:text-page">{title}</h1>

      {action && <div className="flex shrink-0 items-center">{action}</div>}
    </header>
  )
}
