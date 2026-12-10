import { ChevronRight, MessageCircle } from 'lucide-react'

import { Link } from 'react-router'

import { Avatar } from '@/shared/ui/avatar'

import type { Match } from '../model/types'

type MatchCardProps = {
  match: Match
  to: string
}

export function MatchCard({ match, to }: MatchCardProps) {
  const { participant } = match

  const hasChat = match.chatStatus === 'READY' && Boolean(match.chatId)

  return (
    <Link
      to={to}
      className="flex items-center gap-3 rounded-card border border-border bg-background p-4 transition-colors hover:border-primary focus-visible:ring-2 focus-visible:ring-primary focus-visible:outline-none"
    >
      <Avatar name={participant.displayName} src={participant.avatarUrl} size="md" />

      <div className="min-w-0 flex-1">
        <h3 className="truncate text-base font-extrabold text-foreground">
          {participant.displayName}
        </h3>

        <p className="mt-1 text-xs font-medium text-success">Взаимный интерес</p>

        <p className="mt-1 text-xs text-muted">
          {hasChat ? 'Открыть переписку' : 'Начать общение'}
        </p>
      </div>

      {hasChat ? (
        <MessageCircle size={22} className="shrink-0 text-primary" />
      ) : (
        <ChevronRight size={20} className="shrink-0 text-muted" />
      )}
    </Link>
  )
}
