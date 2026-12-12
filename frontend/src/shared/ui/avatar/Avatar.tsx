import { useState } from 'react'

import { cn } from '@/shared/lib/cn'

type AvatarProps = {
  name: string
  src?: string | null
  size?: 'sm' | 'md' | 'lg' | 'xl'
  loading?: 'lazy' | 'eager'
  className?: string
}

const sizes = {
  sm: 'size-8 text-xs',
  md: 'size-12 text-sm',
  lg: 'size-16 text-xl',
  xl: 'size-22 text-2xl',
}

export function Avatar({ name, src, size = 'md', loading = 'lazy', className }: AvatarProps) {
  const [unavailable, setUnavailable] = useState<string>()
  const initials = name
    .trim()
    .split(/\s+/)
    .slice(0, 2)
    .map((word) => word[0])
    .join('')
    .toUpperCase()

  return (
    <div
      className={cn(
        'relative grid shrink-0 place-items-center overflow-hidden rounded-full bg-selected font-extrabold text-primary',
        sizes[size],
        className,
      )}
    >
      {src && src !== unavailable ? (
        <img
          src={src}
          onError={() => setUnavailable(src)}
          alt={name}
          loading={loading}
          decoding="async"
          className="absolute inset-0 size-full object-cover"
        />
      ) : (
        <span aria-label={name}>{initials}</span>
      )}
    </div>
  )
}
