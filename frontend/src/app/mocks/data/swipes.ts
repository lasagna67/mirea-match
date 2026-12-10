import type { Match, SwipeDecision } from '@/entities/match'

export const mockSwipes = new Map<string, SwipeDecision>()

export const mockMatches = new Map<string, Match>()

// Эти кандидаты уже поставили лайк
// нашему demo-student.
export const mockIncomingLikes = new Set(['demo-anna', 'demo-maria'])

export const mockIncomingCreatedAt = new Map(
  Array.from(mockIncomingLikes).map((userId) => [userId, new Date().toISOString()] as const),
)

export function findMatchByUserId(userId: string): Match | null {
  return (
    Array.from(mockMatches.values()).find((match) => match.participant.userId === userId) ?? null
  )
}
