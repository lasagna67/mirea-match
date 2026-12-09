import type { ComponentProps } from 'react'

import { cn } from '@/shared/lib/cn'

export function Card({ className, ...props }: ComponentProps<'div'>) {
  return (
    <div
      {...props}
      className={cn('rounded-card border border-border bg-background p-4', className)}
    />
  )
}
