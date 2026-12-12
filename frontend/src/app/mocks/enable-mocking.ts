import { env } from '@/shared/config/env'

export async function enableMocking() {
  if (import.meta.env.PROD || !env.enableMocks) {
    return
  }

  const { worker } = await import('./browser')

  await worker.start({ onUnhandledRequest: 'bypass' })
}
