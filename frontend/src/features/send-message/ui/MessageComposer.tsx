import { useEffect, useRef, useState } from 'react'

import type { FormEvent } from 'react'

import { Send, X } from 'lucide-react'

import { useChatConnection, useChatSession } from '@/entities/chat'
import type { ChatMessage, SendMessageRequest } from '@/entities/chat'

import { Button } from '@/shared/ui/button'

import { useSendMessage } from '../model/useSendMessage'

type MessageComposerProps = {
  chatId: string
  replyTo: ChatMessage | null

  onCancelReply: () => void

  disabled?: boolean
}

export function MessageComposer({
  chatId,
  replyTo,
  onCancelReply,
  disabled = false,
}: MessageComposerProps) {
  const [text, setText] = useState('')

  const lastAttempt = useRef<SendMessageRequest | null>(null)

  const locked = useRef(false)

  const send = useSendMessage(chatId)
  const { transport } = useChatSession()
  const connected = useChatConnection((state) => state.connected)
  const active = useRef(false)
  const idle = useRef<ReturnType<typeof setTimeout>>(undefined)

  useEffect(
    () => () => {
      clearTimeout(idle.current)
      if (active.current) transport.typing(chatId, false)
      active.current = false
    },
    [transport, chatId, connected, disabled],
  )

  function updateTyping(value: string) {
    clearTimeout(idle.current)
    if (value.trim() && connected && !disabled) {
      if (!active.current) transport.typing(chatId, true)
      active.current = true
      idle.current = setTimeout(() => {
        transport.typing(chatId, false)
        active.current = false
      }, 2000)
    } else {
      if (active.current) transport.typing(chatId, false)
      active.current = false
    }
  }

  const canSend =
    connected && !disabled && !send.isPending && text.trim().length > 0 && text.length <= 1000

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()

    if (!canSend || locked.current) return

    const trimmed = text.trim()

    const replyToId = replyTo?.messageId

    const previous = lastAttempt.current

    const input: SendMessageRequest =
      previous && previous.text === trimmed && previous.replyToId === replyToId
        ? previous
        : {
            clientMessageId: crypto.randomUUID(),

            text: trimmed,

            ...(replyToId ? { replyToId } : {}),
          }

    lastAttempt.current = input

    updateTyping('')
    locked.current = true

    send.mutate(input, {
      onSuccess: () => {
        setText('')
        onCancelReply()

        lastAttempt.current = null
      },

      onSettled: () => {
        locked.current = false
      },
    })
  }

  return (
    <form
      onSubmit={handleSubmit}
      className="min-w-0 shrink-0 space-y-3 border-t border-border bg-background pt-3 pr-[max(12px,env(safe-area-inset-right))] pb-[max(12px,env(safe-area-inset-bottom))] pl-[max(12px,env(safe-area-inset-left))]"
    >
      {replyTo && (
        <div className="flex items-center gap-3 rounded-xl bg-selected p-3">
          <div className="w-1 self-stretch rounded-full bg-primary" />

          <div className="min-w-0 flex-1">
            <p className="text-xs font-bold text-primary">Ответ на сообщение</p>

            <p className="truncate text-sm text-secondary">{replyTo.text}</p>
          </div>

          <button
            type="button"
            aria-label="Отменить ответ"
            disabled={send.isPending}
            onClick={onCancelReply}
            className="shrink-0 text-muted"
          >
            <X size={20} />
          </button>
        </div>
      )}

      {!disabled && !connected && (
        <p role="status" className="text-xs text-muted">
          Восстанавливаем соединение…
        </p>
      )}
      {send.isError && (
        <p role="alert" className="text-xs text-error">
          {send.error.message}
        </p>
      )}

      {disabled ? (
        <p className="py-2 text-center text-sm text-muted">Отправка сообщений недоступна</p>
      ) : (
        <div className="grid min-w-0 grid-cols-[minmax(0,1fr)_auto] items-end gap-2">
          <textarea
            aria-label="Сообщение"
            placeholder="Сообщение..."
            rows={1}
            maxLength={1000}
            value={text}
            readOnly={send.isPending}
            onChange={(event) => {
              setText(event.target.value)
              updateTyping(event.target.value)

              if (send.isError) {
                send.reset()
              }
            }}
            onKeyDown={(event) => {
              if (event.key === 'Enter' && !event.shiftKey && !event.nativeEvent.isComposing) {
                event.preventDefault()

                event.currentTarget.form?.requestSubmit()
              }
            }}
            className="max-h-32 min-h-11 w-full min-w-0 resize-none rounded-2xl border border-border bg-surface px-4 py-2.5 text-base text-foreground outline-none placeholder:text-muted focus:border-primary"
          />

          <Button
            type="submit"
            aria-label="Отправить сообщение"
            disabled={!canSend}
            loading={send.isPending}
            className="size-11 min-w-11 shrink-0 rounded-full p-0"
          >
            <Send size={20} />
          </Button>
        </div>
      )}
    </form>
  )
}
