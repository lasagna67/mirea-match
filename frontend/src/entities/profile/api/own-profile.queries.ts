import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'

import {
  realSessionRecovery,
  syncSessionAccount,
  useDemoSessionStore,
  useSessionStore,
} from '@/entities/session'

import type { Role } from '@/entities/session'

import { profileKeys } from './profile.queries'
import { getPresignedExpiry } from './avatar.api'
import { ownProfileApi } from './own-profile.api'

import type {
  OwnProfile,
  ProfilePatch,
  ProfilePrivacyPatch,
  ProfileReplace,
} from './own-profile.api'

const ownKey = (userId?: string, demoRole?: Role | null) =>
  ['profile', demoRole === undefined ? 'real' : 'demo-contract', demoRole ?? userId] as const

let demoBoundary = new AbortController()
useDemoSessionStore.subscribe((state, previous) => {
  if (state.role !== previous.role) {
    demoBoundary.abort()
    demoBoundary = new AbortController()
  }
})

export function getProfileSession(userId: string, demoRole?: Role) {
  if (demoRole)
    return useDemoSessionStore.getState().role === demoRole
      ? { signal: demoBoundary.signal }
      : undefined
  return useSessionStore.getState().account?.userId === userId
    ? realSessionRecovery.current()
    : undefined
}

export function useOwnProfile(demoRole?: Role | null) {
  const account = useSessionStore((state) => state.account)
  const enabled = useSessionStore((state) => state.status === 'authenticated' && !state.loggingOut)
  return useQuery({
    queryKey: ownKey(account?.userId, demoRole),
    enabled: demoRole === undefined ? enabled && Boolean(account) : Boolean(demoRole),
    queryFn: ({ signal }) => ownProfileApi.getOwn(signal, demoRole ?? undefined),
    refetchInterval: ({ state }) => {
      const expiries = [
        state.data?.avatarUrl,
        state.data?.resumeUrl,
        ...(state.data?.photos ?? []).map(({ url }) => url),
      ].flatMap((url) => {
        const expiry = url ? getPresignedExpiry(url) : undefined
        return expiry === undefined ? [] : [expiry]
      })
      if (!expiries.length || state.status === 'error') return false
      const expiry = Math.min(...expiries)
      return Math.max(30_000, expiry - Date.now() - 30_000)
    },
  })
}

export function useRefreshOwnAvatar(userId: string, demoRole?: Role) {
  const cache = useQueryClient()
  const key = ownKey(userId, demoRole)
  return async (signal: AbortSignal, removed: boolean) => {
    const previousState = cache.getQueryData<OwnProfile>(key)?.state
    await cache.cancelQueries({ queryKey: key, exact: true })
    signal.throwIfAborted()
    if (removed) {
      cache.setQueryData<OwnProfile>(key, (profile) => profile && { ...profile, avatarUrl: null })
    }
    await cache.invalidateQueries({ queryKey: key, exact: true, refetchType: 'none' })
    signal.throwIfAborted()

    const profile = await cache.fetchQuery({
      queryKey: key,
      retry: false,
      queryFn: async ({ signal: querySignal }) => {
        const requestSignal = AbortSignal.any([signal, querySignal])
        const profile = await ownProfileApi.getOwn(requestSignal, demoRole)
        requestSignal.throwIfAborted()
        if (profile.userId !== userId) throw new Error('Session changed')
        return profile
      },
    })
    signal.throwIfAborted()
    if (demoRole) await cache.invalidateQueries({ queryKey: profileKeys.own(demoRole) })
    else if (
      previousState !== profile.state ||
      useSessionStore.getState().account?.profileState !== profile.state
    ) {
      const session = getProfileSession(userId)
      if (session) await syncSessionAccount(session.signal)
    }
  }
}

type SaveProfile = { replace: ProfileReplace } | { patch: ProfilePatch }

export function useSaveOwnProfile(userId: string, demoRole?: Role) {
  const cache = useQueryClient()
  const key = ownKey(userId, demoRole)
  return useMutation({
    retry: false,
    mutationFn: async (input: SaveProfile) => {
      const session = getProfileSession(userId, demoRole)
      if (!session) {
        throw new DOMException('Session changed', 'AbortError')
      }
      const { signal } = session
      const profile =
        'replace' in input
          ? await ownProfileApi.replaceOwn(input.replace, signal, demoRole)
          : await ownProfileApi.updateOwn(input.patch, signal, demoRole)
      await cache.cancelQueries({ queryKey: key })
      signal.throwIfAborted()
      cache.setQueryData(key, profile)
      void cache.invalidateQueries({ queryKey: key })
      if (demoRole) await cache.invalidateQueries({ queryKey: profileKeys.own(demoRole) })
      signal.throwIfAborted()
      return { profile, signal }
    },
  })
}

export function useSaveProfilePrivacy(userId: string) {
  const cache = useQueryClient()
  const key = ownKey(userId)
  return useMutation({
    retry: false,
    mutationFn: async (input: ProfilePrivacyPatch) => {
      const session = realSessionRecovery.current()
      if (!session || useSessionStore.getState().account?.userId !== userId) {
        throw new DOMException('Session changed', 'AbortError')
      }
      const privacy = await ownProfileApi.updatePrivacy(input, session.signal)
      await cache.cancelQueries({ queryKey: key })
      session.signal.throwIfAborted()
      cache.setQueryData<OwnProfile>(key, (profile) => profile && { ...profile, privacy })
      void cache.invalidateQueries({ queryKey: key })
      return privacy
    },
  })
}
