import { useRef, useState } from 'react'
import type { PointerEvent } from 'react'

import {
  animate,
  motion,
  useMotionValue,
  useReducedMotion,
  useSpring,
  useTransform,
} from 'motion/react'

import { Check, X } from 'lucide-react'

import { CandidateCard } from '@/entities/discovery'
import type { Candidate, SearchMode } from '@/entities/discovery'

import type { SwipeDecision } from '@/entities/match'

import { getSwipeDecision } from '../model/swipe'

type SwipeCardProps = {
  candidate: Candidate
  nextCandidate?: Candidate
  mode: SearchMode
  disabled?: boolean

  onSwipe: (decision: SwipeDecision) => Promise<unknown>
  onOpen: () => void
}

type PointerGesture = {
  pointerId: number
  startX: number
  startY: number
  moved: boolean
}

const TAP_THRESHOLD = 3

export function SwipeCard({
  candidate,
  nextCandidate,
  mode,
  disabled = false,
  onSwipe,
  onOpen,
}: SwipeCardProps) {
  const x = useMotionValue(0)

  const reduceMotion = useReducedMotion()

  const rotateTarget = useTransform(x, [-250, 0, 250], [-14, 0, 14])

  const rotate = useSpring(rotateTarget, {
    stiffness: 400,
    damping: 30,
    mass: 0.5,
  })

  const likeOpacity = useTransform(x, [20, 100], [0, 1])

  const dislikeOpacity = useTransform(x, [-100, -20], [1, 0])

  // Анимация задней карточки.
  const nextScale = useTransform(x, [-160, -80, 0, 80, 160], [1, 0.985, 0.94, 0.985, 1])

  const nextY = useTransform(x, [-160, -80, 0, 80, 160], [0, 4, 12, 4, 0])

  const [decision, setDecision] = useState<SwipeDecision | null>(null)

  const locked = useRef(false)

  const gesture = useRef<PointerGesture | null>(null)

  const isLocked = disabled || decision !== null

  function trackPointer(event: PointerEvent<HTMLDivElement>) {
    const current = gesture.current

    if (!current || current.pointerId !== event.pointerId) {
      return
    }

    const distance = Math.hypot(event.clientX - current.startX, event.clientY - current.startY)

    if (distance >= TAP_THRESHOLD) {
      current.moved = true
    }
  }

  function resetPosition() {
    x.stop()

    if (reduceMotion) {
      x.set(0)
      return
    }

    void animate(x, 0, {
      type: 'spring',
      stiffness: 280,
      damping: 26,
      mass: 0.85,
      restDelta: 0.5,
      restSpeed: 5,
    })
  }

  async function commitSwipe(nextDecision: SwipeDecision) {
    if (locked.current || disabled) return

    locked.current = true
    setDecision(nextDecision)

    const direction = nextDecision === 'LIKE' ? 1 : -1

    const exitX = direction * (window.innerWidth + 200)

    x.stop()

    try {
      // Сначала завершаем анимацию вылета.
      if (reduceMotion) {
        x.set(exitX)
      } else {
        await animate(x, exitX, {
          type: 'tween',
          duration: 0.28,
          ease: [0.22, 1, 0.36, 1],
        })
      }

      // Затем сохраняем свайп.
      await onSwipe(nextDecision)
    } catch {
      // При ошибке возвращаем текущую карточку.
      locked.current = false
      setDecision(null)

      resetPosition()
    }
  }

  return (
    <>
      {/* Следующая карточка */}
      {nextCandidate && (
        <motion.div
          aria-hidden="true"
          style={{
            scale: reduceMotion ? 0.94 : nextScale,
            y: reduceMotion ? 12 : nextY,
          }}
          className="pointer-events-none col-start-1 row-start-1 min-w-0 origin-bottom select-none"
        >
          <CandidateCard candidate={nextCandidate} mode={mode} />
        </motion.div>
      )}

      {/* Активная карточка */}
      <motion.div
        role="button"
        tabIndex={0}
        aria-label={`Анкета ${candidate.firstName} ${candidate.lastName}. Стрелка вправо — интересно, влево — пропустить.`}
        aria-disabled={isLocked}
        aria-busy={isLocked}
        style={{
          x,
          rotate: reduceMotion ? 0 : rotate,
          zIndex: 10,
        }}
        drag={isLocked ? false : 'x'}
        dragMomentum={false}
        onPointerDownCapture={(event) => {
          if (locked.current || disabled || !event.isPrimary || event.button !== 0) {
            return
          }

          gesture.current = {
            pointerId: event.pointerId,
            startX: event.clientX,
            startY: event.clientY,
            moved: false,
          }

          event.currentTarget.setPointerCapture(event.pointerId)
        }}
        onPointerMoveCapture={trackPointer}
        onPointerUpCapture={trackPointer}
        onPointerCancelCapture={(event) => {
          if (gesture.current?.pointerId === event.pointerId) {
            gesture.current.moved = true
          }
        }}
        onDragStart={() => {
          if (gesture.current) {
            gesture.current.moved = true
          }
        }}
        onDragEnd={(event, info) => {
          if (gesture.current) {
            gesture.current.moved = true
          }

          if (locked.current || disabled) {
            return
          }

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
        onClick={() => {
          if (locked.current || disabled || gesture.current?.moved) {
            return
          }

          onOpen()
        }}
        onKeyDown={(event) => {
          if (
            event.key !== 'ArrowLeft' &&
            event.key !== 'ArrowRight' &&
            event.key !== 'Enter' &&
            event.key !== ' '
          ) {
            return
          }

          event.preventDefault()

          if (event.repeat || locked.current || disabled) {
            return
          }

          if (event.key === 'ArrowLeft') {
            void commitSwipe('DISLIKE')
          } else if (event.key === 'ArrowRight') {
            void commitSwipe('LIKE')
          } else {
            onOpen()
          }
        }}
        className="relative col-start-1 row-start-1 min-w-0 cursor-grab touch-pan-y rounded-card select-none focus-visible:ring-2 focus-visible:ring-primary focus-visible:outline-none active:cursor-grabbing"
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
    </>
  )
}
