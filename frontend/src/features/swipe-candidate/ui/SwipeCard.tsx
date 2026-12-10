import { useRef, useState } from 'react'

import { animate, motion, useMotionValue, useReducedMotion, useTransform } from 'motion/react'

import { Check, X } from 'lucide-react'

import { CandidateCard } from '@/entities/discovery'

import type { Candidate, SearchMode } from '@/entities/discovery'

import type { SwipeDecision } from '@/entities/match'

import { getSwipeDecision } from '../model/swipe'

type SwipeCardProps = {
  candidate: Candidate
  mode: SearchMode

  onSwipe: (decision: SwipeDecision) => Promise<unknown>

  onOpen: () => void
}

export function SwipeCard({ candidate, mode, onSwipe, onOpen }: SwipeCardProps) {
  const x = useMotionValue(0)

  const reduceMotion = useReducedMotion()

  const rotate = useTransform(x, [-200, 0, 200], [-15, 0, 15])

  const likeOpacity = useTransform(x, [25, 100], [0, 1])

  const dislikeOpacity = useTransform(x, [-100, -25], [1, 0])

  const [decision, setDecision] = useState<SwipeDecision | null>(null)

  // Синхронная блокировка повторного свайпа.
  const locked = useRef(false)

  function resetPosition() {
    void animate(x, 0, {
      type: 'spring',
      stiffness: 350,
      damping: 28,
    })
  }

  async function commitSwipe(nextDecision: SwipeDecision) {
    if (locked.current) return

    locked.current = true
    setDecision(nextDecision)

    const direction = nextDecision === 'LIKE' ? 1 : -1

    x.stop()

    void animate(x, direction * 120, {
      duration: 0.15,
    })

    try {
      await onSwipe(nextDecision)
    } catch {
      locked.current = false

      setDecision(null)

      x.stop()
      resetPosition()
    }
  }

  return (
    <motion.div
      role="button"
      tabIndex={0}
      aria-label={`Анкета ${candidate.firstName} ${candidate.lastName}. Стрелка вправо — интересно, влево — пропустить.`}
      aria-disabled={Boolean(decision)}
      aria-busy={Boolean(decision)}
      style={{
        x,
        rotate: reduceMotion ? 0 : rotate,
        zIndex: 10,
      }}
      initial={{
        opacity: 0,
        scale: reduceMotion ? 1 : 0.96,
      }}
      animate={{
        opacity: 1,
        scale: 1,
      }}
      transition={{
        duration: reduceMotion ? 0 : 0.22,
      }}
      drag={decision ? false : 'x'}
      dragMomentum={false}
      onPointerDownCapture={(event) => {
        if (locked.current || !event.isPrimary || event.button !== 0) {
          return
        }

        event.currentTarget.setPointerCapture(event.pointerId)
      }}
      dragConstraints={{ left: -150, right: 150 }}
      dragElastic={0.15}
      onDragEnd={(event, info) => {
        if (event.type.endsWith('cancel')) {
          resetPosition()
          return
        }

        const result = getSwipeDecision(info.offset.x, info.velocity.x)

        if (!result) {
          resetPosition()
          return
        }

        void commitSwipe(result)
      }}
      onTap={() => {
        if (!locked.current) {
          onOpen()
        }
      }}
      onKeyDown={(event) => {
        if (event.key === 'ArrowLeft') {
          event.preventDefault()

          if (!event.repeat) {
            void commitSwipe('DISLIKE')
          }
        }

        if (event.key === 'ArrowRight') {
          event.preventDefault()

          if (!event.repeat) {
            void commitSwipe('LIKE')
          }
        }

        if (event.key === ' ') {
          event.preventDefault()

          if (!locked.current) {
            onOpen()
          }
        }
      }}
      className="relative col-start-1 row-start-1 cursor-grab touch-pan-y rounded-card select-none focus-visible:ring-2 focus-visible:ring-primary focus-visible:outline-none active:cursor-grabbing"
    >
      <CandidateCard candidate={candidate} mode={mode} />

      {/* LIKE */}
      <motion.div
        style={{ opacity: likeOpacity }}
        aria-hidden="true"
        className="pointer-events-none absolute top-7 left-5 flex -rotate-6 items-center gap-2 rounded-lg border-2 border-success bg-background/95 px-3 py-2 text-sm font-extrabold text-success"
      >
        <Check size={20} />
        Интересно
      </motion.div>

      {/* DISLIKE */}
      <motion.div
        style={{ opacity: dislikeOpacity }}
        aria-hidden="true"
        className="pointer-events-none absolute top-7 right-5 flex rotate-6 items-center gap-2 rounded-lg border-2 border-error bg-background/95 px-3 py-2 text-sm font-extrabold text-error"
      >
        <X size={20} />
        Пропустить
      </motion.div>
    </motion.div>
  )
}
