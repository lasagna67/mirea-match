import { useId } from 'react'
import type { ComponentProps, ReactNode } from 'react'

import { cn } from '@/shared/lib/cn'

type InputProps = ComponentProps<'input'> & {
  label?: string
  error?: string
  endAdornment?: ReactNode
}

export function Input({
  label,
  error,
  endAdornment,
  className,
  id,
  'aria-describedby': describedBy,
  ...props
}: InputProps) {
  const generatedId = useId()
  const inputId = id ?? generatedId
  const errorId = `${inputId}-error`

  return (
    <div className="flex flex-col gap-1.5">
      {label && (
        <label htmlFor={inputId} className="text-sm font-semibold text-foreground">
          {label}
        </label>
      )}

      <div className="relative min-w-0">
        <input
          {...props}
          id={inputId}
          aria-invalid={Boolean(error)}
          aria-describedby={
            [describedBy, error ? errorId : undefined].filter(Boolean).join(' ') || undefined
          }
          className={cn(
            'h-11 w-full min-w-0 rounded-button border bg-background px-3 text-field text-foreground transition-colors outline-none lg:h-12',
            'placeholder:text-muted',
            'focus:border-primary focus:ring-2 focus:ring-primary/10',
            'disabled:opacity-50',
            error ? 'border-error' : 'border-input-border',
            endAdornment && 'pr-14',
            className,
          )}
        />
        {endAdornment && (
          <div className="absolute inset-y-0 right-1 flex items-center">{endAdornment}</div>
        )}
      </div>

      {error && (
        <span id={errorId} className="text-xs text-error">
          {error}
        </span>
      )}
    </div>
  )
}
