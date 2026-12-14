import { disablePush, pushOperation } from '@/shared/lib/push/push'
import { create } from 'zustand'

import { clearCsrfToken, normalizeApiError, queryClient, setCsrfToken } from '@/shared/api'

import type { components, RequestSession } from '@/shared/api'

import { authApi } from '../api/auth.api'

import type { LoginCredentials } from '../api/auth.api'

type Account = components['schemas']['Account']
type SessionInfo = components['schemas']['SessionInfo']

type SessionState = {
  status: 'initializing' | 'authenticated' | 'unauthenticated' | 'unavailable'
  account: Account | null
  loggingOut: boolean
}

export const useSessionStore = create<SessionState>()(() => ({
  status: 'initializing',
  account: null,
  loggingOut: false,
}))

const { getState, setState } = useSessionStore
let boundary = new AbortController()
let revision = 0
let bootstrapFlight: Promise<void> | undefined
let refreshFlight: Promise<boolean> | undefined
let loginFlight: Promise<void> | undefined
let logoutFlight: Promise<void> | undefined
let checkAccessOnly = false

function advanceBoundary() {
  boundary.abort()
  boundary = new AbortController()
}

function clearAccount() {
  void pushOperation(() => disablePush()).catch(() => undefined)
  advanceBoundary()
  clearCsrfToken()
  // QueryClient.clear cancels active queries before removing their caches.
  queryClient.clear()
}

function accept(info: SessionInfo, expected: AbortController) {
  if (expected !== boundary) {
    return false
  }
  const previous = getState().account
  if (
    previous &&
    (previous.userId !== info.account.userId || previous.role !== info.account.role)
  ) {
    clearAccount()
  }
  setCsrfToken(info.csrfToken)
  revision += 1
  checkAccessOnly = false
  setState({ status: 'authenticated', account: info.account })
  return true
}

function endSession() {
  clearAccount()
  checkAccessOnly = false
  setState({ status: 'unauthenticated', account: null })
}

function markUnavailable(expected: AbortController) {
  if (expected === boundary) {
    setState({ status: 'unavailable' })
  }
}

// A response can fail after Gateway has already sent replacement cookies.
async function reconcileCookies(expected: AbortController) {
  if (expected !== boundary) {
    return false
  }
  checkAccessOnly = true
  try {
    return accept(await authApi.me(expected.signal), expected)
  } catch {
    markUnavailable(expected)
    return false
  }
}

function refreshSession() {
  if (!refreshFlight) {
    const expected = boundary
    refreshFlight = (async () => {
      try {
        return accept(await authApi.refresh(), expected)
      } catch (error) {
        if (expected !== boundary) {
          return false
        }
        const { status } = normalizeApiError(error)
        if (status === 401) {
          endSession()
        } else if (status === 503 || status === undefined) {
          return reconcileCookies(expected)
        } else {
          markUnavailable(expected)
        }
        return false
      }
    })().finally(() => {
      refreshFlight = undefined
    })
  }
  return refreshFlight
}

export function bootstrapSession() {
  if (bootstrapFlight) {
    return bootstrapFlight
  }
  if (!['initializing', 'unavailable'].includes(getState().status) || logoutFlight) {
    return Promise.resolve()
  }

  const expected = boundary
  setState({ status: 'initializing' })
  bootstrapFlight = (async () => {
    try {
      accept(await authApi.me(expected.signal), expected)
    } catch (error) {
      if (expected !== boundary) {
        return
      }
      if (normalizeApiError(error).status === 401) {
        if (checkAccessOnly) {
          endSession()
        } else {
          await refreshSession()
        }
      } else {
        markUnavailable(expected)
      }
    }
  })().finally(() => {
    bootstrapFlight = undefined
  })
  return bootstrapFlight
}

// Update the authenticated account without taking the form out of the route tree.
export async function syncSessionAccount(signal: AbortSignal) {
  function current() {
    const session = realSessionRecovery.current()
    if (!session || session.signal !== signal) {
      throw new DOMException('Session changed', 'AbortError')
    }
    return session
  }

  current()
  if (refreshFlight) {
    await refreshFlight
  }

  let info: SessionInfo
  let access = current()
  try {
    info = await authApi.me(signal)
  } catch (error) {
    if (normalizeApiError(error).status !== 401 || !(await realSessionRecovery.recover(access))) {
      throw error
    }
    access = current()
    info = await authApi.me(signal)
  }

  const latest = current()
  if (refreshFlight || latest.revision !== access.revision) {
    // A concurrent refresh may have rotated CSRF while /me was in flight.
    return syncSessionAccount(signal)
  }
  accept(info, boundary)
  current()
  return info.account
}

export function loginSession(credentials: LoginCredentials) {
  if (loginFlight) {
    return loginFlight
  }
  if (getState().status !== 'unauthenticated' || logoutFlight) {
    return Promise.reject(new Error('Вход сейчас недоступен'))
  }

  clearAccount()
  const expected = boundary
  loginFlight = (async () => {
    try {
      accept(await authApi.login(credentials), expected)
    } catch (error) {
      const { status } = normalizeApiError(error)
      if (status === 503 || status === undefined) {
        await reconcileCookies(expected)
      } else {
        throw error
      }
    }
  })().finally(() => {
    loginFlight = undefined
  })
  return loginFlight
}

export function logoutSession() {
  if (!logoutFlight) {
    // Revert query state before the session signal aborts Axios requests.
    const canceledQueries = queryClient.cancelQueries()
    advanceBoundary()
    setState({ loggingOut: true })
    // Wait for cookie-writing requests before sending logout with the latest cookies.
    const pendingCookieWrites = [refreshFlight, loginFlight].filter(Boolean)
    logoutFlight = (async () => {
      await canceledQueries
      await Promise.allSettled(pendingCookieWrites)
      try {
        await pushOperation(() => disablePush(getState().account?.userId))
        await authApi.logout()
      } catch (error) {
        if (pendingCookieWrites.length) {
          const expected = boundary
          // A concurrent refresh may have rotated CSRF before logout failed.
          const info = await authApi.me(expected.signal).catch(() => undefined)
          if (info) {
            accept(info, expected)
          }
        }
        throw error
      }
      endSession()
    })().finally(() => {
      setState({ loggingOut: false })
      logoutFlight = undefined
      if (getState().status === 'authenticated') {
        // Failed logout keeps the account; resume reads with the new session signal.
        void queryClient.invalidateQueries({ type: 'active' })
      }
    })
  }
  return logoutFlight
}

export const realSessionRecovery = {
  current(): RequestSession | undefined {
    if (getState().status === 'authenticated' && !getState().loggingOut) {
      return { signal: boundary.signal, revision }
    }
  },

  async recover(request: RequestSession) {
    if (request.signal !== realSessionRecovery.current()?.signal) {
      return false
    }

    if (request.revision === revision) {
      await refreshSession()
    }
    const current = realSessionRecovery.current()
    return current?.signal === request.signal && current.revision !== request.revision
  },
}
