import { LoaderCircle } from 'lucide-react'

export function PageLoader() {
  return (
    <div
      role="status"
      className="flex min-h-dvh flex-col items-center justify-center gap-3 bg-background"
    >
      <LoaderCircle size={32} className="animate-spin text-primary motion-reduce:animate-none" />

      <p className="text-sm text-muted">Загрузка...</p>
    </div>
  )
}
