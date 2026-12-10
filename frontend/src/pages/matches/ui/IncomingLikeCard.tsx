import { ChevronRight } from 'lucide-react'
import { Link } from 'react-router'

import type { IncomingLike, SwipeDecision } from '@/entities/match'

import { Avatar } from '@/shared/ui/avatar'
import { Button } from '@/shared/ui/button'
import { Card } from '@/shared/ui/card'

type IncomingLikeCardProps = {
  like: IncomingLike
  profilePath: string
  disabled?: boolean
  pendingDecision?: SwipeDecision
  error?: string

  onDecision: (decision: SwipeDecision) => void
}

export function IncomingLikeCard({
  like,
  profilePath,
  disabled = false,
  pendingDecision,
  error,
  onDecision,
}: IncomingLikeCardProps) {
  const { sender } = like

  return (
    <Card className="space-y-4">
      <Link to={profilePath} state={{ from: 'matches' }} className="flex items-center gap-3">
        <Avatar name={sender.displayName} src={sender.avatarUrl} size="md" />

        <div className="min-w-0 flex-1">
          <h3 className="truncate text-base font-extrabold text-foreground">
            {sender.displayName}
          </h3>

          <p className="mt-1 text-xs text-muted">Хочет познакомиться</p>
        </div>

        <ChevronRight size={18} className="shrink-0 text-muted" />
      </Link>

      <div className="grid grid-cols-2 gap-2">
        <Button disabled={disabled} onClick={() => onDecision('LIKE')}>
          {pendingDecision === 'LIKE' ? 'Принимаем...' : 'Принять'}
        </Button>

        <Button variant="secondary" disabled={disabled} onClick={() => onDecision('DISLIKE')}>
          {pendingDecision === 'DISLIKE' ? 'Отклоняем...' : 'Отклонить'}
        </Button>
      </div>

      {error && (
        <p role="alert" className="rounded-button bg-error-background p-3 text-xs text-error">
          {error}
        </p>
      )}
    </Card>
  )
}
