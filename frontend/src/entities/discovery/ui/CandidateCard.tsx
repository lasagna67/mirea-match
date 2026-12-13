import { Avatar } from '@/shared/ui/avatar'
import { Badge } from '@/shared/ui/badge'

import type { Candidate, SearchMode } from '../model/types'

type CandidateCardProps = {
  candidate: Candidate
  mode: SearchMode
}

export function CandidateCard({ candidate, mode }: CandidateCardProps) {
  const fullName = `${candidate.firstName} ${candidate.lastName}`

  const typed = mode === 'TEAM' ? candidate.skills : candidate.interests
  const tags = [...new Set([...typed, ...(candidate.tags ?? [])])]

  return (
    <article className="overflow-hidden rounded-card border border-border bg-background shadow-sm">
      <div className="relative flex h-[clamp(220px,43dvh,420px)] items-center justify-center overflow-hidden bg-selected">
        {candidate.photos[0] ? (
          <img
            src={candidate.photos[0]}
            alt={fullName}
            draggable={false}
            loading="eager"
            decoding="async"
            className="size-full object-cover"
          />
        ) : (
          <Avatar
            name={fullName}
            size="xl"
            className="size-28 bg-background text-4xl text-primary"
          />
        )}

        {candidate.goals[0] && (
          <div className="absolute bottom-3 left-3 max-w-[calc(100%-24px)]">
            <span className="rounded-pill bg-foreground px-3 py-1.5 text-xs font-medium text-background">
              {candidate.goals[0]}
            </span>
          </div>
        )}
      </div>

      <div className="space-y-3 p-4">
        <div>
          <h2 className="text-2xl font-extrabold tracking-tight text-foreground">{fullName}</h2>

          <p className="mt-1 text-sm text-muted">
            {[candidate.institute, candidate.course && `${candidate.course} курс`]
              .filter(Boolean)
              .join(' · ')}
          </p>
        </div>

        <p className="line-clamp-2 text-sm leading-relaxed text-secondary">{candidate.bio}</p>

        <div className="flex flex-wrap gap-1.5">
          {tags.slice(0, 6).map((tag) => (
            <Badge key={tag}>{tag}</Badge>
          ))}
        </div>
      </div>
    </article>
  )
}
