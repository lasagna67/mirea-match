import { cn } from '@/shared/lib/cn'

type BrandProps = {
  variant?: 'default' | 'inverse'
  className?: string
}

export function Brand({ variant = 'default', className }: BrandProps) {
  const inverse = variant === 'inverse'

  const accent = inverse ? 'currentColor' : 'var(--color-primary)'

  return (
    <span
      className={cn(
        'inline-flex items-center gap-2',
        inverse ? 'text-white' : 'text-foreground',
        className,
      )}
    >
      <svg viewBox="0 0 32 32" fill="none" className="size-8 shrink-0" aria-hidden="true">
        <circle cx="16" cy="16" r="13" stroke="currentColor" strokeWidth="1.5" />

        <circle cx="16" cy="16" r="8.5" stroke="currentColor" strokeWidth="1.4" />

        <circle cx="16" cy="16" r="4" stroke={accent} strokeWidth="1.6" />

        <ellipse
          cx="16"
          cy="16"
          rx="14.5"
          ry="5.5"
          transform="rotate(-32 16 16)"
          stroke={accent}
          strokeWidth="1.4"
        />
      </svg>

      <span className="text-2xl font-extrabold tracking-tight">Matcher</span>
    </span>
  )
}
