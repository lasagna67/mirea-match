import { useInfiniteQuery, useMutation, useQueryClient } from '@tanstack/react-query'

import { useNavigate } from 'react-router'
import { chatKeys } from '@/entities/chat'
import type { Role } from '@/entities/session'
import { getProfileSession } from '@/entities/profile'

import { eventApi, eventQueries } from '@/entities/event'
import { ReportUserButton } from '@/features/report-user'
import { Avatar } from '@/shared/ui/avatar'
import { Button } from '@/shared/ui/button'

export function EventMembers({
  eventId,
  accountId,
  demoRole,
  canOpenChat,
}: {
  eventId: string
  accountId?: string
  demoRole?: Role
  canOpenChat: boolean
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
              <li key={user.userId} className="flex items-center gap-3">
                <Avatar name={user.displayName} src={user.avatarUrl} size="md" />
                <span className="min-w-0 flex-1 text-sm font-bold wrap-anywhere">
                  {user.displayName}
                </span>
                {accountId && <ReportUserButton real targetUserId={user.userId} />}
                {canOpenChat && (
                  <Button
                    size="sm"
                    variant="secondary"
                    loading={openChat.isPending && openChat.variables === user.userId}
                    disabled={openChat.isPending}
                    onClick={() => openChat.mutate(user.userId)}
                  >
                    Написать
                  </Button>
                )}
              </li>
            ))}
          </ul>
        ) : (
          !members.hasNextPage && (
            <p className="text-sm text-muted">Нет участников с доступным профилем.</p>
          )
        ))}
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
