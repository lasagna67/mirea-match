import { RefreshCw } from 'lucide-react'
import { useRegisterSW } from 'virtual:pwa-register/react'

import { Button } from '@/shared/ui/button'

export function PWAUpdatePrompt() {
  const {
    needRefresh: [needRefresh, setNeedRefresh],
    updateServiceWorker,
  } = useRegisterSW({
    onRegisterError(error) {
      console.error('Service Worker registration failed', error)
    },
  })

  if (!needRefresh) {
    return null
  }

  return (
    <div
      role="status"
      className="fixed inset-x-4 bottom-24 z-50 mx-auto max-w-sm space-y-3 rounded-card border border-border bg-background p-4 shadow-lg md:inset-x-auto md:right-6 md:bottom-6"
    >
      <div className="flex items-center gap-2 text-primary">
        <RefreshCw size={20} />

        <h2 className="font-extrabold">Доступно обновление</h2>
      </div>

      <p className="text-sm text-secondary">
        Вышла новая версия Matcher. Сохраните изменения перед обновлением приложения.
      </p>

      <div className="flex gap-2">
        <Button className="flex-1" variant="secondary" onClick={() => setNeedRefresh(false)}>
          Позже
        </Button>

        <Button className="flex-1" onClick={() => void updateServiceWorker(true)}>
          Обновить
        </Button>
      </div>
    </div>
  )
}
