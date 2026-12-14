import { apiClient } from '@/shared/api'
import type { components } from '@/shared/api'

const storageKey = 'mirea-push-owner'
type Receipt = { accountId: string; subscriptionId: string; endpoint: string }
let flight: Promise<unknown> = Promise.resolve()

export const pushSupported = () =>
  window.isSecureContext &&
  'Notification' in window &&
  'serviceWorker' in navigator &&
  'PushManager' in window

// Serialize browser subscription changes, including session-boundary cleanup.
export function pushOperation<T>(action: () => Promise<T>): Promise<T> {
  const next = flight.then(action, action)
  flight = next.catch(() => undefined)
  return next
}

function receipt(): Receipt | null {
  const value = localStorage.getItem(storageKey)
  if (!value) return null
  try {
    return JSON.parse(value) as Receipt
  } catch {
    return null
  }
}

async function registration() {
  const value = await navigator.serviceWorker.getRegistration()
  if (!value?.active)
    throw new Error('Push доступен после установки PWA Service Worker. Обновите страницу.')
  return value
}

export async function restorePush(accountId: string, current: () => boolean) {
  const sw = await registration()
  const subscription = await sw.pushManager.getSubscription()
  const saved = receipt()
  if (!subscription) {
    if (saved?.accountId === accountId && current()) {
      await apiClient.delete(`/me/push-subscriptions/${encodeURIComponent(saved.subscriptionId)}`)
    }
    localStorage.removeItem(storageKey)
    return false
  }
  if (!saved || saved.accountId !== accountId || saved.endpoint !== subscription.endpoint) {
    await subscription.unsubscribe()
    localStorage.removeItem(storageKey)
    return false
  }
  if (!current()) return false
  await savePush(subscription, accountId, current)
  return true
}

async function savePush(subscription: PushSubscription, accountId: string, current: () => boolean) {
  if (!current()) {
    await subscription.unsubscribe()
    throw new Error('Сессия изменилась')
  }
  const data = subscription.toJSON()
  if (!data.endpoint || !data.keys?.p256dh || !data.keys.auth)
    throw new Error('Некорректная подписка браузера')
  const response = await apiClient.put<components['schemas']['PushSubscriptionReceipt']>(
    '/me/push-subscriptions',
    { endpoint: data.endpoint, keys: data.keys },
  )
  localStorage.setItem(
    storageKey,
    JSON.stringify({
      accountId,
      endpoint: data.endpoint,
      subscriptionId: response.data.subscriptionId,
    }),
  )
  if (!current()) {
    await subscription.unsubscribe()
    throw new Error('Сессия изменилась')
  }
}

export async function enablePush(accountId: string, current: () => boolean) {
  const key = import.meta.env.VITE_VAPID_PUBLIC_KEY
  if (!key) throw new Error('Публичный VAPID key не настроен при сборке')
  const bytes = Uint8Array.from(atob(key.replace(/-/g, '+').replace(/_/g, '/')), (value) =>
    value.charCodeAt(0),
  )
  if (bytes.length !== 65 || bytes[0] !== 4) throw new Error('Некорректный VAPID public key')
  const sw = await registration()
  const subscription = await sw.pushManager.subscribe({
    userVisibleOnly: true,
    applicationServerKey: bytes,
  })
  try {
    await savePush(subscription, accountId, current)
  } catch (error) {
    await subscription.unsubscribe()
    throw error
  }
}

export async function disablePush(accountId?: string) {
  if (!pushSupported()) return
  const saved = receipt()
  const sw = await navigator.serviceWorker.getRegistration()
  const subscription = await sw?.pushManager.getSubscription()
  // Revoke browser delivery even when the API is offline or the session has expired.
  if (subscription && !(await subscription.unsubscribe()))
    throw new Error('Не удалось отключить Push в браузере')
  if (saved && saved.accountId === accountId) {
    await apiClient.delete(`/me/push-subscriptions/${encodeURIComponent(saved.subscriptionId)}`)
  }
  localStorage.removeItem(storageKey)
  for (const notification of (await sw?.getNotifications()) ?? []) notification.close()
}
