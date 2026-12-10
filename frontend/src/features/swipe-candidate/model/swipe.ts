import type { SwipeDecision } from '@/entities/match'

export const SWIPE_THRESHOLD = 100

export const SWIPE_VELOCITY = 700

export function getSwipeDecision(offset: number, velocity: number): SwipeDecision | null {
  const passedDistance = Math.abs(offset) >= SWIPE_THRESHOLD

  const passedVelocity =
    Math.abs(offset) >= 45 &&
    Math.abs(velocity) >= SWIPE_VELOCITY &&
    Math.sign(offset) === Math.sign(velocity)

  if (!passedDistance && !passedVelocity) {
    return null
  }

  return offset > 0 ? 'LIKE' : 'DISLIKE'
}
