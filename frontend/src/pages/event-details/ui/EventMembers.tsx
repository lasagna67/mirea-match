import { useInfiniteQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { X } from 'lucide-react'
import { useId, useState } from 'react'
import { createPortal } from 'react-dom'

import { useNavigate } from 'react-router'
import { chatKeys } from '@/entities/chat'
import type { Role } from '@/entities/session'
import { getProfileSession } from '@/entities/profile'

import { eventApi, eventKeys, eventQueries } from '@/entities/event'
import { ReportUserButton } from '@/features/report-user'
import { Avatar } from '@/shared/ui/avatar'
import { Button } from '@/shared/ui/button'

export function EventMembers({
  eventId,
  accountId,
  demoRole,
  canOpenChat,
  canReject,
}: {
  eventId: string
  accountId?: string
  demoRole?: Role
  canOpenChat: boolean
  canReject: boolean
}) {
  const navigate = useNavigate()
  const cache = useQueryClient()
  const openChat = useMutation({
    mutationFn: (id: string) => {
      const session = getProfileSession(accountId ?? '', demoRole)
      if (!session) throw new DOMException('Session changed', 'AbortError')
      return eventApi.openMemberChat(eventId, id, session.signal).then((chat) => {
        session.signal.throwIfAborted()
        return chat
      })
    },
    onSuccess: (chat) => {
      void cache.invalidateQueries({ queryKey: chatKeys.lists() })
      navigate(`/chats/${encodeURIComponent(chat.chatId)}`)
    },
  })
  const members = useInfiniteQuery(eventQueries.members(eventId, accountId))
  const items = members.data?.pages.flatMap((page) => page.items) ?? []
  const titleId = useId()
  const [selectedId, setSelectedId] = useState<string>()
  const selected = items.find(({ user }) => user.userId === selectedId)?.user
  const reject = useMutation({
    mutationFn: async (studentId: string) => {
      const session = getProfileSession(accountId ?? '', demoRole)
      if (!session) throw new DOMException('Session changed', 'AbortError')
      await eventApi.rejectMember(eventId, studentId, session.signal)
      session.signal.throwIfAborted()
    },
    retry: false,
    onSuccess: async () => {
      await Promise.all([
        cache.invalidateQueries({ queryKey: eventKeys.members(eventId, accountId) }),
        cache.invalidateQueries({ queryKey: eventKeys.detail(eventId, accountId) }),
        cache.invalidateQueries({ queryKey: eventKeys.lists(accountId) }),
        cache.invalidateQueries({ queryKey: eventKeys.lists() }),
      ])
      setSelectedId(undefined)
    },
  })

  return (
    <>
      {members.isPending && (
        <p role="status" className="text-sm text-muted">
          Загрузка участников…
        </p>
      )}
      {members.isError && (
        <p role="alert" className="text-sm text-error">
          {members.error.message}
        </p>
      )}
      {members.isError && !members.isFetchNextPageError && (
        <Button variant="secondary" onClick={() => void members.refetch()}>
          Повторить загрузку участников
        </Button>
      )}
      {members.data &&
        (items.length ? (
          <ul className="space-y-3">
            {items.map(({ user }) => (
              <li key={user.userId} className="flex flex-wrap items-center gap-x-3 gap-y-2">
                <Avatar name={user.displayName} src={user.avatarUrl} size="md" />
                <span className="min-w-0 flex-[1_0_7rem] text-sm font-bold wrap-anywhere">
                  {user.displayName}
                </span>
                {accountId && <ReportUserButton real targetUserId={user.userId} />}
                {canOpenChat && (
                  <div className="ml-auto flex items-center gap-2">
                    <Button
                      size="sm"
                      variant="secondary"
                      loading={openChat.isPending && openChat.variables === user.userId}
                      disabled={openChat.isPending}
                      onClick={() => openChat.mutate(user.userId)}
                    >
                      Написать
                    </Button>
                    {canReject && (
                      <button
                        type="button"
                        aria-label={`Отклонить заявку студента ${user.displayName}`}
                        title="Отклонить заявку"
                        aria-haspopup="dialog"
                        className="flex size-10 items-center justify-center rounded-full bg-error-background text-error hover:bg-error hover:text-on-error focus-visible:ring-2 focus-visible:ring-error"
                        disabled={reject.isPending}
                        onClick={() => {
                          reject.reset()
                          setSelectedId(user.userId)
                        }}
                      >
                        <X size={20} aria-hidden="true" />
                      </button>
                    )}
                  </div>
                )}
              </li>
            ))}
          </ul>
        ) : (
          !members.hasNextPage && (
            <p className="text-sm text-muted">Нет участников с доступным профилем.</p>
          )
        ))}
      {canReject &&
        selected &&
        createPortal(
          <dialog
            ref={(dialog) => {
              if (dialog && !dialog.open) dialog.showModal()
            }}
            aria-labelledby={titleId}
            onClose={() => setSelectedId(undefined)}
            onCancel={(event) => {
              if (reject.isPending) event.preventDefault()
            }}
            className="m-auto max-h-[85dvh] w-[calc(100%-32px)] max-w-[400px] space-y-4 overflow-y-auto rounded-card border border-border bg-background p-5 text-foreground shadow-xl backdrop:bg-black/40"
          >
            <h2 id={titleId} className="text-lg font-extrabold">
              Вы уверены, что хотите отклонить заявку студента?
            </h2>
            <div className="flex items-center gap-3">
              <Avatar name={selected.displayName} src={selected.avatarUrl} size="sm" />
              <span className="text-sm font-bold wrap-anywhere">{selected.displayName}</span>
            </div>
            <p className="text-sm text-secondary">
              Студент больше не сможет подать заявку на это мероприятие.
            </p>
            {reject.isError && (
              <p role="alert" className="text-sm text-error">
                {reject.error.message}
              </p>
            )}
            <div className="grid grid-cols-2 gap-3">
              <Button
                autoFocus
                variant="secondary"
                disabled={reject.isPending}
                onClick={() => setSelectedId(undefined)}
              >
                Нет
              </Button>
              <Button
                variant="danger"
                className="px-2"
                loading={reject.isPending}
                onClick={() => reject.mutate(selected.userId)}
              >
                Да, отклонить
              </Button>
            </div>
          </dialog>,
          document.body,
        )}
      {openChat.error && (
        <p role="alert" className="text-sm text-error">
          {openChat.error.message}
        </p>
      )}
      {members.hasNextPage && (
        <Button
          variant="secondary"
          loading={members.isFetchingNextPage}
          disabled={members.isFetching}
          onClick={() => void members.fetchNextPage()}
        >
          {members.isFetchNextPageError ? 'Повторить загрузку' : 'Загрузить ещё участников'}
        </Button>
      )}
    </>
  )
}
