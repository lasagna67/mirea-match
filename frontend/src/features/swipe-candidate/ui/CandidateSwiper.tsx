import { Hand, SearchX } from 'lucide-react'

import type { Candidate, SearchMode } from '@/entities/discovery'

import { Button } from '@/shared/ui/button'
import { Card } from '@/shared/ui/card'

import { useSwipeMutation } from '../model/useSwipeMutation'

import { SwipeCard } from './SwipeCard'

import { CandidateCard } from '@/entities/discovery'

type CandidateSwiperProps = {
  candidates: Candidate[]
  mode: SearchMode

  onOpenProfile: (userId: string) => void
  onMatch: (matchId: string) => void
  onResetFilters: () => void
}

export function CandidateSwiper({
  candidates,
  mode,
  onOpenProfile,
  onMatch,
  onResetFilters,
}: CandidateSwiperProps) {
  const mutation = useSwipeMutation()

  const candidate = candidates[0]
  const nextCandidate = candidates[1]

  return (
    <div className="space-y-4">
      <div className="relative isolate grid pb-3">
        {/* Задний слой стека */}
        {nextCandidate && (
          <div
            aria-hidden="true"
            className="pointer-events-none col-start-1 row-start-1 origin-bottom translate-y-2 scale-[0.96] select-none"
          >
            <CandidateCard candidate={nextCandidate} mode={mode} />
          </div>
        )}

        {/* Активная карточка */}
        {candidate ? (
          <SwipeCard
            key={candidate.userId}
            candidate={candidate}
            mode={mode}
            onOpen={() => onOpenProfile(candidate.userId)}
            onSwipe={(decision) =>
              mutation.mutateAsync(
                {
                  targetUserId: candidate.userId,
                  decision,
                },
                {
                  onSuccess: (result) => {
                    if (result.match) {
                      onMatch(result.match.matchId)
                    }
                  },
                },
              )
            }
          />
        ) : (
          <Card key="empty" className="col-start-1 row-start-1 space-y-3 py-12 text-center">
            <SearchX size={40} className="mx-auto text-primary" />

            <h2 className="text-lg font-extrabold">Анкет больше нет</h2>

            <p className="text-sm text-secondary">
              Попробуйте изменить фильтры или вернитесь позже.
            </p>

            <Button variant="secondary" onClick={onResetFilters}>
              Сбросить фильтры
            </Button>
          </Card>
        )}
      </div>

      {mutation.isError && (
        <div
          role="alert"
          className="space-y-1 rounded-button bg-error-background p-3 text-sm text-error"
        >
          <p className="font-bold">Не удалось сохранить свайп</p>

          <p>{mutation.error.message}</p>

          <p>Попробуйте повторить жест.</p>
        </div>
      )}

      {mutation.isPending ? (
        <p role="status" className="text-center text-xs text-muted">
          Сохраняем решение...
        </p>
      ) : candidate ? (
        <div className="flex items-center justify-center gap-2 text-xs text-muted">
          <Hand size={17} />

          <span>Влево — дальше · Вправо — интересно</span>
        </div>
      ) : null}
    </div>
  )
}
