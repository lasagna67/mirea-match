import { ChevronRight, MessageCircle } from 'lucide-react'

import { Link } from 'react-router'

import { Avatar } from '@/shared/ui/avatar'

import type { Match } from '../model/types'

type MatchCardProps = {
  match: Match
  to: string
  profilePath: string
}

export function MatchCard({ match, to, profilePath }: MatchCardProps) {
  const { participant } = match

  const hasChat = match.chatStatus === 'READY' && Boolean(match.chatId)

  return (
    <div className="flex items-center gap-3 rounded-card border border-border bg-background p-4 transition-colors hover:border-primary">
      <Link
        to={profilePath}
        state={{ from: 'matches' }}
        aria-label={`Открыть профиль ${participant.displayName}`}
        className="shrink-0 rounded-full focus-visible:ring-2 focus-visible:ring-primary focus-visible:outline-none"
      >
        <Avatar name={participant.displayName} src={participant.avatarUrl} size="md" />
      </Link>

      <div className="min-w-0 flex-1">
        <h3 className="truncate text-base font-extrabold text-foreground">
          <Link to={profilePath} state={{ from: 'matches' }}>
            {participant.displayName}
          </Link>
        </h3>

        <p className="mt-1 text-xs font-medium text-success">Взаимный интерес</p>

        <p className="mt-1 text-xs text-muted">
          <Link to={to}>{hasChat ? 'Открыть переписку' : 'Начать общение'}</Link>
        </p>
      </div>

      <Link
        to={to}
        aria-label={hasChat ? 'Открыть переписку' : 'Начать общение'}
        className="shrink-0 rounded-button focus-visible:ring-2 focus-visible:ring-primary focus-visible:outline-none"
      >
        {hasChat ? (
          <MessageCircle size={22} className="shrink-0 text-primary" />
        ) : (
          <ChevronRight size={20} className="shrink-0 text-muted" />
        )}
      </Link>
    </div>
  )
}
