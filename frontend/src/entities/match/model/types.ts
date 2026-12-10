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

export type IncomingLike = {
  sender: MatchParticipant
  createdAt: string
}

export type IncomingLikePage = {
  items: IncomingLike[]
  nextCursor: string | null
}

export type MatchPage = {
  items: Match[]
  nextCursor: string | null
}
