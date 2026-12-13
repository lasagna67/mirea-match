import { apiClient } from '@/shared/api'

import type { Role } from '@/entities/session'

import { profileRequest } from './own-profile.api'

import type { operations } from '@/shared/api'

type GetPublicProfile = operations['getPublicProfile']

export async function getPublicProfile(
  userId: GetPublicProfile['parameters']['path']['userId'],
  signal?: AbortSignal,
  demoRole?: Role,
) {
  const { data } = await apiClient.get<
    GetPublicProfile['responses'][200]['content']['application/json']
  >(`/profiles/${encodeURIComponent(userId)}`, profileRequest(signal, demoRole))
  return data
}
