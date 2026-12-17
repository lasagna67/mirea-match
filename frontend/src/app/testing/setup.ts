import '@testing-library/jest-dom/vitest'

import { setTimeout as settleSockets } from 'node:timers/promises'

import { cleanup, configure } from '@testing-library/react'
import { afterAll, afterEach, beforeAll, vi } from 'vitest'

import { mockChatOwners, mockChats, mockMessages, mockReadCursors } from '@/app/mocks/data/chats'
import {
  mockAutomaticEventTags,
  mockEventCreates,
  mockEventMembers,
  mockEvents,
  mockRejectedMembers,
} from '@/app/mocks/data/events'
import { mockNotificationReads, mockGeneratedNotifications } from '@/app/mocks/data/notifications'
import { mockProfiles } from '@/app/mocks/data/profiles'
import { mockCatalog } from '@/app/mocks/data/catalog'
import { mockProfileUploads } from '@/app/mocks/handlers/profile-media'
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
  restoreMap(mockNotificationReads),
  restoreMap(mockGeneratedNotifications),
  restoreMap(mockChats),
  restoreMap(mockChatOwners),
  restoreMap(mockEventMembers),
  restoreMap(mockRejectedMembers),
  restoreMap(mockEventCreates),
  restoreMap(mockAutomaticEventTags),
  restoreMap(mockMessages),
  restoreMap(mockReadCursors),
  restoreMap(mockReports),
  restoreMap(mockReportAttempts),
  restoreMap(mockMatches),
  restoreMap(mockSwipes),
  restoreMap(mockProfileUploads),
  restoreObject(mockEvents),
  restoreObject(mockProfiles),
  restoreObject(mockCatalog),
  restoreObject(mockPrivacy),
  restoreObject(mockNotificationSettings),
]

configure({ asyncUtilTimeout: 2500 })

// jsdom lacks pointer capture; keep ownership so gesture code can release it normally.
const pointerCaptures = new Map<number, Element>()
if (!Element.prototype.setPointerCapture) {
  Object.defineProperties(Element.prototype, {
    setPointerCapture: {
      configurable: true,
      value(this: Element, pointerId: number) {
        pointerCaptures.set(pointerId, this)
      },
    },
    hasPointerCapture: {
      configurable: true,
      value(this: Element, pointerId: number) {
        return pointerCaptures.get(pointerId) === this
      },
    },
    releasePointerCapture: {
      configurable: true,
      value(this: Element, pointerId: number) {
        if (pointerCaptures.get(pointerId) === this) pointerCaptures.delete(pointerId)
      },
    },
  })
  const releaseCapture = (event: PointerEvent) => pointerCaptures.delete(event.pointerId)
  document.addEventListener('pointerup', releaseCapture)
  document.addEventListener('pointercancel', releaseCapture)
}

// jsdom does not open native dialogs. The browser suite uses the native implementation.
if (!HTMLDialogElement.prototype.showModal) {
  Object.defineProperty(HTMLDialogElement.prototype, 'showModal', {
    value(this: HTMLDialogElement) {
      this.open = true
    },
  })
}

beforeAll(() => server.listen({ onUnhandledRequest: 'error' }))

afterEach(async () => {
  cleanup()
  pointerCaptures.clear()
  // Drain MSW registration and close events before resetting handlers and fixtures.
  await settleSockets(0)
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
