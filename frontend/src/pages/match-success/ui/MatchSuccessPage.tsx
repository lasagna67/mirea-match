import { useQuery } from '@tanstack/react-query'

import { motion } from 'motion/react'

import { Blend } from 'lucide-react'

import { useNavigate, useParams } from 'react-router'

import { CancelMatchButton, matchQueries } from '@/entities/match'

import { profileQueries } from '@/entities/profile'

import { useSearchNavigationStore } from '@/entities/discovery'

import { useDemoSessionStore, useSessionStore } from '@/entities/session'

import { Avatar } from '@/shared/ui/avatar'
import { Button } from '@/shared/ui/button'
import { PageHeader } from '@/shared/ui/page-header'

import { StartChatButton } from '@/features/start-chat'

export function MatchSuccessPage() {
  const navigate = useNavigate()

  const { matchId = '' } = useParams()

  const role = useDemoSessionStore((state) => state.role)

  const account = useSessionStore((state) => state.account)

  const lastSearchPath = useSearchNavigationStore((state) => state.lastSearchPath)

  const { data: match, isPending, isError, error, refetch } = useQuery(matchQueries.detail(matchId))

  const { data: ownProfile } = useQuery(profileQueries.own(role))

  const ownName = ownProfile
    ? `${ownProfile.firstName} ${ownProfile.lastName}`
    : (account?.email ?? 'Вы')

  function continueSearch() {
    navigate(lastSearchPath, {
      replace: true,
    })
  }

  return (
    <section className="min-h-full md:bg-surface">
      <PageHeader
        title="Новое знакомство"
        onBack={continueSearch}
        className="mx-auto w-full max-w-[500px] md:bg-transparent md:py-6"
      />

      <div className="mx-auto w-full max-w-[500px] space-y-5 px-4 pb-8">
        {!matchId ? (
          <p className="text-sm text-error">Мэтч не найден</p>
        ) : isPending ? (
          <div
            role="status"
            aria-label="Загрузка мэтча"
            className="h-72 animate-pulse rounded-card bg-tag"
          />
        ) : isError ? (
          <div className="space-y-3">
            <p className="text-sm text-error">{error.message}</p>

            <Button onClick={() => void refetch()}>Повторить</Button>
          </div>
        ) : (
          <>
            <motion.section
              initial={{
                opacity: 0,
                scale: 0.96,
              }}
              animate={{
                opacity: 1,
                scale: 1,
              }}
              transition={{
                duration: 0.3,
              }}
              className="relative isolate space-y-6 overflow-hidden rounded-card bg-selected px-5 py-10 text-center"
            >
              <svg
                viewBox="0 0 400 400"
                fill="none"
                aria-hidden="true"
                className="pointer-events-none absolute -top-32 -right-32 -z-10 size-96 text-primary opacity-15"
              >
                <circle cx="200" cy="200" r="170" stroke="currentColor" />

                <circle cx="200" cy="200" r="120" stroke="currentColor" />

                <ellipse
                  cx="200"
                  cy="200"
                  rx="195"
                  ry="70"
                  transform="rotate(-35 200 200)"
                  stroke="currentColor"
                />
              </svg>

              <div className="flex items-center justify-center">
                <Avatar
                  name={ownName}
                  src={ownProfile?.photos[0]}
                  size="xl"
                  loading="eager"
                  className="border-3 border-selected"
                />

                <div className="z-10 -mx-2 grid size-11 shrink-0 place-items-center rounded-full border-3 border-selected bg-primary text-on-primary">
                  <Blend size={22} />
                </div>

                <Avatar
                  name={match.participant.displayName}
                  src={match.participant.avatarUrl}
                  size="xl"
                  loading="eager"
                  className="border-3 border-selected"
                />
              </div>

              <div className="space-y-3">
                <h1 className="text-4xl font-extrabold tracking-tight text-foreground">
                  {match.status === 'CANCELED' ? 'Мэтч отменён' : 'У вас мэтч!'}
                </h1>

                <p className="text-sm leading-relaxed text-secondary">
                  {match.status === 'CANCELED'
                    ? 'Контакты недоступны.'
                    : `Вы и ${match.participant.displayName} проявили взаимный интерес.`}
                </p>
              </div>
            </motion.section>

            <StartChatButton
              role={role ?? (account?.role === 'STUDENT' ? 'student' : '')}
              match={match}
            />
            <CancelMatchButton match={match} />
          </>
        )}

        <Button variant="secondary" size="lg" className="w-full" onClick={continueSearch}>
          Продолжить поиск
        </Button>
      </div>
    </section>
  )
}
