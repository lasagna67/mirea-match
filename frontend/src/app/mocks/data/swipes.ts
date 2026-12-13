import type { Match, SwipeDecision } from '@/entities/match'

export const mockSwipes = new Map<string, { decision: SwipeDecision; at: number }>()

export const mockMatches = new Map<string, Match>()

// Кандидаты, которые уже поставили лайк демостуденту.
export const mockIncomingLikes = new Set([
  'c3c60240-64a8-56df-bedd-f255e8d95141',
  '4cad705e-9abf-57f2-adc5-01b7d97d0a9e',
])

export const mockIncomingCreatedAt = new Map(
  Array.from(mockIncomingLikes).map(
    (userId, index) => [userId, new Date(Date.now() - index * 1000).toISOString()] as const,
  ),
)

export function findMatchByUserId(userId: string): Match | null {
  return (
    Array.from(mockMatches.values()).find((match) => match.participant.userId === userId) ?? null
  )
}

export function activeSwipe(userId: string) {
  const swipe = mockSwipes.get(userId)
  return swipe && (swipe.decision === 'LIKE' || Date.now() - swipe.at < 7 * 24 * 60 * 60 * 1000)
    ? swipe.decision
    : undefined
}
