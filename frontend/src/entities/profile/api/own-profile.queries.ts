import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'

import { realSessionRecovery, useSessionStore } from '@/entities/session'

import { getPresignedExpiry } from './avatar.api'
import { ownProfileApi } from './own-profile.api'

import type {
  OwnProfile,
  ProfilePatch,
  ProfilePrivacyPatch,
  ProfileReplace,
} from './own-profile.api'

const ownKey = (userId?: string) => ['profile', 'real', userId] as const

export function useOwnProfile() {
  const account = useSessionStore((state) => state.account)
  const enabled = useSessionStore((state) => state.status === 'authenticated' && !state.loggingOut)
  return useQuery({
    queryKey: ownKey(account?.userId),
    enabled: enabled && Boolean(account),
    queryFn: ({ signal }) => ownProfileApi.getOwn(signal),
    refetchInterval: ({ state }) => {
      const url = state.data?.avatarUrl
      const expiry = url ? getPresignedExpiry(url) : undefined
      if (expiry === undefined || state.status === 'error') return false
      return Math.max(30_000, expiry - Date.now() - 30_000)
    },
  })
}

export function useRefreshOwnAvatar(userId: string) {
  const cache = useQueryClient()
  const key = ownKey(userId)
  return async (signal: AbortSignal, removed: boolean) => {
    await cache.cancelQueries({ queryKey: key, exact: true })
    signal.throwIfAborted()
    if (removed) {
      cache.setQueryData<OwnProfile>(key, (profile) => profile && { ...profile, avatarUrl: null })
    }
    await cache.invalidateQueries({ queryKey: key, exact: true, refetchType: 'none' })
    signal.throwIfAborted()

    await cache.fetchQuery({
      queryKey: key,
      retry: false,
      queryFn: async ({ signal: querySignal }) => {
        const requestSignal = AbortSignal.any([signal, querySignal])
        const profile = await ownProfileApi.getOwn(requestSignal)
        requestSignal.throwIfAborted()
        if (profile.userId !== userId) throw new Error('Session changed')
        return profile
      },
    })
    signal.throwIfAborted()
  }
}

type SaveProfile = { replace: ProfileReplace } | { patch: ProfilePatch }

export function useSaveOwnProfile(userId: string) {
  const cache = useQueryClient()
  const key = ownKey(userId)
  return useMutation({
    retry: false,
    mutationFn: async (input: SaveProfile) => {
      const session = realSessionRecovery.current()
      if (!session || useSessionStore.getState().account?.userId !== userId) {
        throw new DOMException('Session changed', 'AbortError')
      }
      const { signal } = session
      const profile =
        'replace' in input
          ? await ownProfileApi.replaceOwn(input.replace, signal)
          : await ownProfileApi.updateOwn(input.patch, signal)
      await cache.cancelQueries({ queryKey: key })
      signal.throwIfAborted()
      cache.setQueryData(key, profile)
      void cache.invalidateQueries({ queryKey: key })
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
