import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'

import { realSessionRecovery, useSessionStore } from '@/entities/session'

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
  })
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
