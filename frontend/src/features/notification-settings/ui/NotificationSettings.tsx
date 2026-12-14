import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { notificationApi, notificationKeys, notificationQueries } from '@/entities/notification'
import type { NotificationCategoryCode } from '@/entities/notification'
import { getProfileSession } from '@/entities/profile'
import { useSessionStore } from '@/entities/session'
import { Button } from '@/shared/ui/button'
import { Card } from '@/shared/ui/card'
import { Switch } from '@/shared/ui/switch'

const categories: NotificationCategoryCode[] = ['new_match', 'new_message', 'new_event', 'new_like']

export function NotificationSettings() {
  const accountId = useSessionStore((state) => state.account?.userId ?? '')
  const loggingOut = useSessionStore((state) => state.loggingOut)
  const cache = useQueryClient()
  const query = useQuery(notificationQueries.settings(null, accountId))
  const mutation = useMutation({
    mutationFn: async ({
      category,
      enabled,
    }: {
      category: NotificationCategoryCode
      enabled: boolean
    }) => {
      const session = getProfileSession(accountId)
      if (!session) throw new DOMException('Session changed', 'AbortError')
      const result = await notificationApi.setEnabled('', category, { enabled }, session.signal)
      session.signal.throwIfAborted()
      return result
    },
    onSuccess: () =>
      cache.invalidateQueries({ queryKey: notificationKeys.settings(null, accountId) }),
  })
  return (
    <Card className="space-y-4">
      <h2 className="font-extrabold">Уведомления</h2>
      {query.isPending && <p role="status">Загрузка настроек…</p>}
      {query.isError && (
        <p role="alert">
          {query.error.message}{' '}
          <Button size="sm" variant="secondary" onClick={() => void query.refetch()}>
            Повторить
          </Button>
        </p>
      )}
      {query.data?.items
        .filter((item) => categories.includes(item.categoryCode))
        .map((item) => (
          <div key={item.categoryCode} className="flex items-center justify-between gap-4 text-sm">
            <span>{item.title}</span>
            <Switch
              label={item.title}
              checked={item.enabled}
              disabled={loggingOut || mutation.isPending}
              onChange={(enabled) => mutation.mutate({ category: item.categoryCode, enabled })}
            />
          </div>
        ))}
      {mutation.isError && (
        <p role="alert" className="text-sm text-error">
          {mutation.error.message} Повторите изменение.
        </p>
      )}
    </Card>
  )
}
