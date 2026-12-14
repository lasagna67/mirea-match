import type { ReactNode } from 'react'

import { Badge } from '@/shared/ui/badge'

export function ProfileSection({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="space-y-3 border-b border-border py-4 last:border-b-0 md:max-[1025px]:first:pt-0 md:max-[1025px]:last:pb-0">
      <h2 className="text-base font-extrabold text-foreground lg:text-section">{title}</h2>

      {children}
    </section>
  )
}

export function ProfileTags({ tags }: { tags: string[] }) {
  if (!tags.length) {
    return <p className="text-sm text-muted">Пока ничего не добавлено</p>
  }

  return (
    <div className="flex flex-wrap gap-2">
      {tags.map((tag) => (
        <Badge key={tag}>{tag}</Badge>
      ))}
    </div>
  )
}
