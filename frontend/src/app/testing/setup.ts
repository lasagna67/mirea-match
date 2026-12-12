import '@testing-library/jest-dom/vitest'

import { cleanup, configure } from '@testing-library/react'
import { afterAll, afterEach, beforeAll, vi } from 'vitest'

import { mockChats, mockMessages, mockReadCursors } from '@/app/mocks/data/chats'
import { mockEvents } from '@/app/mocks/data/events'
import { mockProfiles } from '@/app/mocks/data/profiles'
import { mockReportAttempts, mockReports } from '@/app/mocks/data/reports'
import { mockNotificationSettings, mockPrivacy } from '@/app/mocks/data/settings'
import { mockMatches, mockSwipes } from '@/app/mocks/data/swipes'
import { useSearchNavigationStore } from '@/entities/discovery'
import { useDemoSessionStore } from '@/entities/session'
import { clearCsrfToken } from '@/shared/api/csrf'
import { useThemeStore } from '@/shared/model/theme.store'

import { server } from './server'

function restoreMap<K, V>(map: Map<K, V>) {
  const snapshot = structuredClone(map)

  return () => {
    map.clear()
    for (const [key, value] of structuredClone(snapshot)) {
      map.set(key, value)
    }
  }
}

function restoreObject<T extends object>(target: T) {
  const snapshot = structuredClone(target)
  return () => Object.assign(target, structuredClone(snapshot))
}

const restoreFixtures = [
  restoreMap(mockChats),
  restoreMap(mockMessages),
  restoreMap(mockReadCursors),
  restoreMap(mockReports),
  restoreMap(mockReportAttempts),
  restoreMap(mockMatches),
  restoreMap(mockSwipes),
  restoreObject(mockEvents),
  restoreObject(mockProfiles),
  restoreObject(mockPrivacy),
  restoreObject(mockNotificationSettings),
]

configure({ asyncUtilTimeout: 2500 })

// jsdom does not open native dialogs. The browser suite uses the native implementation.
if (!HTMLDialogElement.prototype.showModal) {
  Object.defineProperty(HTMLDialogElement.prototype, 'showModal', {
    value(this: HTMLDialogElement) {
      this.open = true
    },
  })
}

beforeAll(() => server.listen({ onUnhandledRequest: 'error' }))

afterEach(() => {
  cleanup()
  server.resetHandlers()
  restoreFixtures.forEach((restore) => restore())

  useDemoSessionStore.setState(useDemoSessionStore.getInitialState(), true)
  useSearchNavigationStore.setState(useSearchNavigationStore.getInitialState(), true)
  useThemeStore.setState(useThemeStore.getInitialState(), true)
  sessionStorage.clear()
  localStorage.clear()
  clearCsrfToken()
  vi.useRealTimers()
})

afterAll(() => server.close())
