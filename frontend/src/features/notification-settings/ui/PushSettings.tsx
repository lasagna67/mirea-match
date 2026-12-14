import { useEffect, useState } from 'react'
import { useMutation } from '@tanstack/react-query'
import { useSessionStore } from '@/entities/session'
import {
  disablePush,
  enablePush,
  pushOperation,
  pushSupported,
  restorePush,
} from '@/shared/lib/push/push'
import { Button } from '@/shared/ui/button'
import { Card } from '@/shared/ui/card'

export function PushSettings() {
  const accountId = useSessionStore((state) => state.account?.userId ?? '')
  const loggingOut = useSessionStore((state) => state.loggingOut)
  const [enabled, setEnabled] = useState(false)
  const [error, setError] = useState('')
  const supported = pushSupported()
  const current = () => {
    const session = useSessionStore.getState()
    return (
      session.status === 'authenticated' &&
      !session.loggingOut &&
      session.account?.userId === accountId
    )
  }
  useEffect(() => {
    if (!supported) return
    let active = true
    void pushOperation(() => restorePush(accountId, () => active && current()))
      .then((value) => {
        if (active) setEnabled(value)
      })
      .catch((reason: unknown) => {
        if (active)
          setError(reason instanceof Error ? reason.message : 'Не удалось восстановить Push')
      })
    return () => {
      active = false
    }
    // Account changes remount this component.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [accountId, supported])
  const mutation = useMutation({
    mutationFn: async () => {
      setError('')
      if (!enabled && (await Notification.requestPermission()) !== 'granted')
        throw new Error('Разрешите уведомления в настройках браузера')
      await pushOperation(() => (enabled ? disablePush(accountId) : enablePush(accountId, current)))
      if (current()) setEnabled(!enabled)
    },
  })
  return (
    <Card className="space-y-3">
      <h2 className="font-extrabold">Push на этом устройстве</h2>
      <p className="text-sm text-muted">
        {!supported
          ? 'Этот браузер не поддерживает Push. На iOS установите приложение на главный экран.'
          : Notification.permission === 'denied'
            ? 'Уведомления запрещены в настройках браузера.'
            : enabled
              ? 'Push включён'
              : 'Push выключен'}
      </p>
      {supported && (
        <Button
          variant="secondary"
          disabled={loggingOut || mutation.isPending}
          onClick={() => mutation.mutate()}
        >
          {enabled ? 'Отключить Push' : 'Включить Push'}
        </Button>
      )}
      {(error || mutation.isError) && (
        <p role="alert" className="text-sm text-error">
          {mutation.error?.message || error}
        </p>
      )}
    </Card>
  )
}
