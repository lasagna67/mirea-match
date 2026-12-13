import { useInfiniteQuery } from '@tanstack/react-query'

import { notificationQueries } from '@/entities/notification'
import type { NotificationCategoryCode } from '@/entities/notification'
import { useDemoSessionStore, useSessionStore } from '@/entities/session'
import { useReadNotification } from '@/features/read-notification'
import { Badge } from '@/shared/ui/badge'
import { Button } from '@/shared/ui/button'
import { Card } from '@/shared/ui/card'
import { PageHeader } from '@/shared/ui/page-header'

const categories: Record<NotificationCategoryCode, string> = {
  new_match: 'Новый мэтч',
  new_message: 'Новое сообщение',
  new_event: 'Новое мероприятие',
  new_like: 'Новый лайк',
  match_cancelled: 'Мэтч отменён',
}

const dateFormat = new Intl.DateTimeFormat('ru-RU', { dateStyle: 'medium', timeStyle: 'short' })

export function NotificationsPage() {
  const accountId = useSessionStore((state) => state.account?.userId)
  const demoRole = useDemoSessionStore((state) => state.role)
  const role = accountId ? undefined : (demoRole ?? undefined)
  const read = useReadNotification(accountId, role)
  const notifications = useInfiniteQuery(notificationQueries.pages(accountId, role))
  const items = notifications.data?.pages.flatMap((page) => page.items) ?? []

  return (
    <section className="min-h-full md:bg-surface">
      <PageHeader
        title="Уведомления"
        action={
          <Button
            size="sm"
            variant="secondary"
            disabled={!notifications.data?.pages[0]?.unreadCount || read.isPending}
            loading={read.isPending && read.variables === undefined}
            onClick={() => {
              if (!read.isPending) read.mutate(undefined)
            }}
          >
            Прочитать все
          </Button>
        }
        className="mx-auto w-full max-w-content md:bg-transparent md:px-8 md:py-6"
      />
      <div className="mx-auto w-full max-w-content space-y-4 px-4 pb-8 md:px-8">
        {notifications.isPending ? (
          <div role="status" aria-label="Загрузка уведомлений" className="space-y-4">
            <div className="h-28 animate-pulse rounded-card bg-tag" />
            <div className="h-28 animate-pulse rounded-card bg-tag" />
          </div>
        ) : notifications.data && !items.length ? (
          <Card className="py-8 text-center">
            <h2 className="font-extrabold">Уведомлений пока нет</h2>
          </Card>
        ) : items.length > 0 ? (
          <ul className="space-y-4">
            {items.map((notification) => (
              <li key={notification.notificationId}>
                <Card className="min-w-0 space-y-3 wrap-anywhere">
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <Badge>{categories[notification.categoryCode]}</Badge>
                    <span
                      className={
                        notification.readAt
                          ? 'text-xs text-muted'
                          : 'text-xs font-bold text-primary'
                      }
                    >
                      {notification.readAt ? 'Прочитано' : 'Не прочитано'}
                    </span>
                  </div>
                  <h2 className="font-extrabold text-foreground">{notification.title}</h2>
                  {notification.content && (
                    <p className="text-sm whitespace-pre-wrap text-secondary">
                      {notification.content}
                    </p>
                  )}
                  {!notification.readAt && (
                    <Button
                      size="sm"
                      variant="secondary"
                      disabled={read.isPending}
                      loading={read.isPending && read.variables === notification.notificationId}
                      onClick={() => {
                        if (!read.isPending) read.mutate(notification.notificationId)
                      }}
                    >
                      Прочитать
                    </Button>
                  )}
                  <time dateTime={notification.createdAt} className="block text-xs text-muted">
                    {dateFormat.format(new Date(notification.createdAt))}
                  </time>
                </Card>
              </li>
            ))}
          </ul>
        ) : null}
        {read.isError && (
          <div className="space-y-3">
            <p role="alert" className="text-sm text-error">
              {read.error.message}
            </p>
            <Button size="sm" variant="secondary" onClick={() => read.mutate(read.variables)}>
              Повторить отметку
            </Button>
          </div>
        )}
        {notifications.isError && (
          <div className="space-y-3">
            <p role="alert" className="text-sm text-error">
              {notifications.error.message}
            </p>
            {!notifications.isFetchNextPageError && (
              <Button variant="secondary" onClick={() => void notifications.refetch()}>
                Повторить загрузку
              </Button>
            )}
          </div>
        )}
        {notifications.hasNextPage && (
          <Button
            variant="secondary"
            loading={notifications.isFetchingNextPage}
            disabled={notifications.isFetching}
            onClick={() => void notifications.fetchNextPage()}
          >
            {notifications.isFetchNextPageError ? 'Повторить загрузку' : 'Ещё уведомления'}
          </Button>
        )}
      </div>
    </section>
  )
}
