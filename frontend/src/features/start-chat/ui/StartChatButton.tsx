import { MessageCircle } from 'lucide-react'
import { useNavigate } from 'react-router'

import type { Match } from '@/entities/match'
import { Button } from '@/shared/ui/button'

export function StartChatButton({ role, match }: { role: string; match: Match }) {
  const navigate = useNavigate()
  const chatId = match.chatStatus === 'READY' ? match.chatId : null
  return (
    <Button
      className="w-full"
      disabled={role !== 'student' || !chatId || match.status !== 'CONFIRMED'}
      onClick={() => chatId && navigate(`/chats/${encodeURIComponent(chatId)}`)}
    >
      <MessageCircle size={20} />
      {chatId ? 'Начать общение' : 'Чат готовится…'}
    </Button>
  )
}
