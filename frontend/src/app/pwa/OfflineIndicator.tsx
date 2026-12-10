import { WifiOff } from 'lucide-react'

import { useOnlineStatus } from '@/shared/lib/hooks/useOnlineStatus'

export function OfflineIndicator() {
  const isOnline = useOnlineStatus()

  if (isOnline) {
    return null
  }

  return (
    <div
      role="status"
      className="pointer-events-none fixed inset-x-0 top-0 z-50 flex items-center justify-center gap-2 bg-error-background px-3 pt-[env(safe-area-inset-top)] text-sm font-medium text-error"
    >
      <div className="flex items-center gap-2 py-2">
        <WifiOff size={16} />
        Нет подключения к интернету
      </div>
    </div>
  )
}
