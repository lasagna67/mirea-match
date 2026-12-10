import { useRef } from 'react'

import { MessageCircle } from 'lucide-react'

import { useNavigate } from 'react-router'

import type { Match } from '@/entities/match'

import { Button } from '@/shared/ui/button'

import { useStartChat } from '../model/useStartChat'

type StartChatButtonProps = {
  role: string
  match: Match
}

export function StartChatButton({ role, match }: StartChatButtonProps) {
  const navigate = useNavigate()

  const locked = useRef(false)

  const startChat = useStartChat(role, match)

  const hasChat = match.chatStatus === 'READY' && Boolean(match.chatId)

  function openChat(chatId: string) {
    navigate(`/chats/${encodeURIComponent(chatId)}`)
  }

  function handleClick() {
    if (
      locked.current ||
      startChat.isPending ||
      role !== 'student' ||
      match.status !== 'CONFIRMED'
    ) {
      return
    }

    // Если чат уже существует,
    // новый запрос не нужен.
    if (hasChat && match.chatId) {
      openChat(match.chatId)
      return
    }

    locked.current = true

    startChat.mutate(undefined, {
      onSuccess: (chat) => {
        openChat(chat.chatId)
      },

      onSettled: () => {
        locked.current = false
      },
    })
  }

  return (
    <div className="space-y-2">
      <Button
        className="w-full"
        disabled={role !== 'student' || match.status !== 'CONFIRMED'}
        loading={startChat.isPending}
        onClick={handleClick}
      >
        <MessageCircle size={20} />

        {hasChat ? 'Открыть чат' : 'Начать общение'}
      </Button>

      {startChat.isError && (
        <p role="alert" className="rounded-button bg-error-background p-3 text-xs text-error">
          {startChat.error.message}
        </p>
      )}
    </div>
  )
}
