import { useInfiniteQuery } from '@tanstack/react-query'

import { eventQueries } from '@/entities/event'
import { ReportUserButton } from '@/features/report-user'
import { Avatar } from '@/shared/ui/avatar'
import { Button } from '@/shared/ui/button'

export function EventMembers({ eventId, accountId }: { eventId: string; accountId: string }) {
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
                <ReportUserButton real targetUserId={user.userId} />
              </li>
            ))}
          </ul>
        ) : (
          !members.hasNextPage && (
            <p className="text-sm text-muted">Нет участников с доступным профилем.</p>
          )
        ))}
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
