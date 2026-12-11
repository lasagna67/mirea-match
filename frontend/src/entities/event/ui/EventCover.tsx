import { CalendarDays } from 'lucide-react'

import { cn } from '@/shared/lib/cn'

type EventCoverProps = {
  label?: string
  className?: string
}

export function EventCover({ label = 'Мероприятие', className }: EventCoverProps) {
  return (
    <div
      className={cn(
        'relative flex h-36 items-end overflow-hidden bg-brand-surface p-4 text-on-brand-surface',
        className,
      )}
    >
      <div
        aria-hidden="true"
        className="absolute -top-20 -right-10 size-64 rounded-full border border-white/20"
      />

      <div
        aria-hidden="true"
        className="absolute -top-10 right-0 size-44 rounded-full border border-white/25"
      />

      <div
        aria-hidden="true"
        className="absolute top-3 right-12 size-20 rounded-full border border-white/25"
      />

      <span className="relative flex items-center gap-2 rounded-full bg-white/15 px-3 py-1.5 text-xs font-semibold">
        <CalendarDays size={14} />

        {label}
      </span>
    </div>
  )
}
