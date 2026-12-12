import { apiClient } from '@/shared/api'

import type { operations } from '@/shared/api'

type GetPublicProfile = operations['getPublicProfile']

export async function getPublicProfile(
  userId: GetPublicProfile['parameters']['path']['userId'],
  signal?: AbortSignal,
) {
  const { data } = await apiClient.get<
    GetPublicProfile['responses'][200]['content']['application/json']
  >(`/profiles/${encodeURIComponent(userId)}`, { signal })
  return data
}
