import type { ComponentProps } from 'react'

import { cn } from '@/shared/lib/cn'

type BadgeVariant = 'default' | 'primary' | 'success' | 'error'

type BadgeProps = ComponentProps<'span'> & {
  variant?: BadgeVariant
}

const variants: Record<BadgeVariant, string> = {
  default: 'bg-tag text-secondary',
  primary: 'bg-selected text-primary',
  success: 'bg-success/10 text-success',
  error: 'bg-error-background text-error',
}

export function Badge({ variant = 'default', className, ...props }: BadgeProps) {
  return (
    <span
      {...props}
      className={cn(
        'inline-flex items-center rounded-pill px-3 py-1 text-xs font-medium',
        variants[variant],
        className,
      )}
    />
  )
}
