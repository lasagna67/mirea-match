import { useInfiniteQuery } from '@tanstack/react-query'

import { UsersRound, MessageCircle } from 'lucide-react'

import { Navigate } from 'react-router'

import { CancelMatchButton, MatchCard, matchQueries } from '@/entities/match'

import { useSearchNavigationStore } from '@/entities/discovery'

import { useDemoSessionStore, useSessionStore } from '@/entities/session'

import { useSwipeMutation } from '@/features/swipe-candidate'

import { Button } from '@/shared/ui/button'
import { Card } from '@/shared/ui/card'
import { PageHeader } from '@/shared/ui/page-header'

import { IncomingLikeCard } from './IncomingLikeCard'

function ListSkeleton() {
  return (
    <div role="status" aria-label="Загрузка" className="space-y-3">
      <div className="h-32 animate-pulse rounded-card bg-tag" />

      <div className="h-24 animate-pulse rounded-card bg-tag" />
    </div>
  )
}

function ListError({ message, onRetry }: { message: string; onRetry: () => void }) {
  return (
    <Card className="space-y-3">
      <p className="text-sm text-error">{message}</p>

      <Button onClick={onRetry}>Повторить</Button>
    </Card>
  )
}

export function MatchesPage() {
  const demoRole = useDemoSessionStore((state) => state.role)
  const realRole = useSessionStore((state) => state.account?.role)
  const isStudent = demoRole === 'student' || realRole === 'STUDENT'

  const lastSearchPath = useSearchNavigationStore((state) => state.lastSearchPath)

  const incoming = useInfiniteQuery({
    ...matchQueries.incomingPages(),
    enabled: isStudent,
  })

  const confirmed = useInfiniteQuery({
    ...matchQueries.listPages(),
    enabled: isStudent,
  })

  const incomingItems = incoming.data?.pages.flatMap((page) => page.items) ?? []
  const confirmedItems = confirmed.data?.pages.flatMap((page) => page.items) ?? []

  const mutation = useSwipeMutation()

  const search = lastSearchPath.includes('?') ? `?${lastSearchPath.split('?')[1]}` : ''

  if (!isStudent) {
    return <Navigate to="/events" replace />
  }

  return (
    <section className="min-h-full md:bg-surface">
      <PageHeader
        title="Мэтчи"
        className="mx-auto w-full max-w-[1200px] md:bg-transparent md:px-8 md:py-6"
      />

      <div className="mx-auto w-full max-w-[1200px] px-4 pb-8 md:px-8">
        <div className="grid gap-8 lg:grid-cols-2 lg:items-start">
          {/* Входящие заявки */}
          <section className="min-w-0 space-y-3">
            <div className="flex items-center justify-between gap-3">
              <h2 className="text-lg font-extrabold text-foreground">Входящие заявки</h2>

              {incoming.data && (
                <span className="rounded-full bg-selected px-3 py-1 text-xs font-bold text-primary">
                  {incomingItems.length}
                </span>
              )}
            </div>

            {incoming.isPending ? (
              <ListSkeleton />
            ) : incoming.isError && !incoming.data ? (
              <ListError message={incoming.error.message} onRetry={() => void incoming.refetch()} />
            ) : incomingItems.length ? (
              incomingItems.map((like) => {
                const isCurrent = mutation.variables?.targetUserId === like.sender.userId

                return (
                  <IncomingLikeCard
                    key={like.sender.userId}
                    like={like}
                    profilePath={`/search/${encodeURIComponent(like.sender.userId)}${search}`}
                    disabled={mutation.isPending}
                    pendingDecision={
                      isCurrent && mutation.isPending ? mutation.variables?.decision : undefined
                    }
                    error={isCurrent && mutation.isError ? mutation.error.message : undefined}
                    onDecision={(decision) => {
                      if (mutation.isPending) return

                      mutation.mutate({
                        targetUserId: like.sender.userId,
                        decision,
                      })
                    }}
                  />
                )
              })
            ) : (
              <Card className="space-y-3 py-8 text-center">
                <UsersRound size={36} className="mx-auto text-primary" />

                <h3 className="font-extrabold">Пока нет заявок</h3>

                <p className="text-sm leading-relaxed text-muted">
                  Новые заявки на знакомство появятся здесь.
                </p>
              </Card>
            )}
            {incoming.hasNextPage && (
              <Button
                loading={incoming.isFetchingNextPage}
                onClick={() => void incoming.fetchNextPage()}
              >
                Ещё заявки
              </Button>
            )}
          </section>

          {/* Подтверждённые мэтчи */}
          <section className="min-w-0 space-y-3">
            <div className="flex items-center justify-between gap-3">
              <h2 className="text-lg font-extrabold text-foreground">Подтверждённые мэтчи</h2>

              {confirmed.data && (
                <span className="rounded-full bg-selected px-3 py-1 text-xs font-bold text-primary">
                  {confirmedItems.length}
                </span>
              )}
            </div>

            {confirmed.isPending ? (
              <ListSkeleton />
            ) : confirmed.isError && !confirmed.data ? (
              <ListError
                message={confirmed.error.message}
                onRetry={() => void confirmed.refetch()}
              />
            ) : confirmedItems.length ? (
              confirmedItems.map((match) => (
                <div key={match.matchId}>
                  <MatchCard
                    match={match}
                    profilePath={`/search/${encodeURIComponent(match.participant.userId)}${search}`}
                    to={
                      match.chatStatus === 'READY' && match.chatId
                        ? `/chats/${encodeURIComponent(match.chatId)}`
                        : `/matches/${encodeURIComponent(match.matchId)}/success`
                    }
                  />
                  <CancelMatchButton match={match} />
                </div>
              ))
            ) : (
              <Card className="space-y-3 py-8 text-center">
                <MessageCircle size={36} className="mx-auto text-primary" />

                <h3 className="font-extrabold">Пока нет мэтчей</h3>

                <p className="text-sm leading-relaxed text-muted">
                  Взаимные знакомства появятся здесь.
                </p>
              </Card>
            )}
            {confirmed.hasNextPage && (
              <Button
                loading={confirmed.isFetchingNextPage}
                onClick={() => void confirmed.fetchNextPage()}
              >
                Ещё мэтчи
              </Button>
            )}
          </section>
        </div>
      </div>
    </section>
  )
}
