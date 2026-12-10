export type SwipeDecision = 'LIKE' | 'DISLIKE'

export type SwipeRequest = {
  decision: SwipeDecision
}

export type MatchParticipant = {
  userId: string
  displayName: string
  avatarUrl: string | null
}

export type Match = {
  matchId: string
  participant: MatchParticipant

  status: 'CONFIRMED' | 'CANCELED'

  chatStatus: 'READY' | 'PENDING'
  chatId: string | null

  matchedAt: string
}

export type SwipeResult = {
  targetUserId: string
  decision: SwipeDecision
  match: Match | null
}
