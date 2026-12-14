import { afterEach, expect, it, vi } from 'vitest'
import { apiClient } from '@/shared/api'
import { disablePush, pushOperation, restorePush } from './push'

function browser(owner = 'a') {
  vi.stubGlobal('isSecureContext', true)
  vi.stubGlobal('PushManager', class {})
  vi.stubGlobal('Notification', class {})
  const unsubscribe = vi.fn().mockResolvedValue(true)
  const subscription = {
    endpoint: 'https://push.example/device',
    unsubscribe,
    toJSON: () => ({
      endpoint: 'https://push.example/device',
      keys: { p256dh: 'public', auth: 'auth' },
    }),
  }
  const getNotifications = vi.fn().mockResolvedValue([])
  Object.defineProperty(navigator, 'serviceWorker', {
    configurable: true,
    value: {
      getRegistration: vi.fn().mockResolvedValue({
        active: {},
        pushManager: { getSubscription: vi.fn().mockResolvedValue(subscription) },
        getNotifications,
      }),
    },
  })
  localStorage.setItem(
    'mirea-push-owner',
    JSON.stringify({
      accountId: owner,
      subscriptionId: 'receipt',
      endpoint: subscription.endpoint,
    }),
  )
  return { unsubscribe }
}

afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
  localStorage.clear()
  Reflect.deleteProperty(navigator, 'serviceWorker')
})

it('revokes a subscription belonging to another account without transferring it', async () => {
  const { unsubscribe } = browser()
  const put = vi.spyOn(apiClient, 'put')
  expect(await restorePush('b', () => true)).toBe(false)
  expect(unsubscribe).toHaveBeenCalledOnce()
  expect(put).not.toHaveBeenCalled()
})

it('restores a known subscription through PUT and deletes by receipt', async () => {
  const { unsubscribe } = browser()
  vi.spyOn(apiClient, 'put').mockResolvedValue({ data: { subscriptionId: 'receipt' } })
  const remove = vi.spyOn(apiClient, 'delete').mockResolvedValue({})
  expect(await restorePush('a', () => true)).toBe(true)
  await disablePush('a')
  expect(unsubscribe).toHaveBeenCalledOnce()
  expect(remove).toHaveBeenCalledWith('/me/push-subscriptions/receipt')
  expect(localStorage.getItem('mirea-push-owner')).toBeNull()
})

it('revokes browser delivery even if server deletion fails and preserves receipt for retry', async () => {
  const { unsubscribe } = browser()
  vi.spyOn(apiClient, 'delete').mockRejectedValue(new Error('offline'))
  await expect(disablePush('a')).rejects.toThrow('offline')
  expect(unsubscribe).toHaveBeenCalledOnce()
  expect(localStorage.getItem('mirea-push-owner')).not.toBeNull()
})

it('serializes cleanup after pending registration', async () => {
  const calls: string[] = []
  await Promise.all([
    pushOperation(async () => {
      await Promise.resolve()
      calls.push('save')
    }),
    pushOperation(async () => {
      calls.push('cleanup')
    }),
  ])
  expect(calls).toEqual(['save', 'cleanup'])
})
