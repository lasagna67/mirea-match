import { apiClient } from '@/shared/api'
import type { Role } from '@/entities/session'
import { profileRequest } from './own-profile.api'

import type { components, operations } from '@/shared/api'

type AvatarUploadURLRequest = components['schemas']['AvatarUploadURLRequest']
type AvatarUploadConfirmation = components['schemas']['AvatarUploadConfirmation']
type AvatarUploadURL =
  operations['createProfileAvatarUploadUrl']['responses'][200]['content']['application/json']

const endpoint = '/me/profile/avatar'

export async function createAvatarUploadURL(input: AvatarUploadURLRequest, signal?: AbortSignal) {
  return (await apiClient.post<AvatarUploadURL>(`${endpoint}/upload-url`, input, { signal })).data
}

// Fetch keeps storage requests outside the Gateway client and omits cookies even on the same origin.
export async function uploadAvatar(uploadUrl: string, file: File, signal?: AbortSignal) {
  const expiry = getPresignedExpiry(uploadUrl)
  if (expiry !== undefined && expiry <= Date.now()) {
    throw new Error('AVATAR_URL_EXPIRED')
  }

  const response = await fetch(uploadUrl, {
    method: 'PUT',
    body: file.slice(),
    credentials: 'omit',
    redirect: 'error',
    referrerPolicy: 'no-referrer',
    signal,
  })
  if (!response.ok) {
    const body = response.status === 403 || response.status === 400 ? await response.text() : ''
    if (/<Code>RequestExpired<\/Code>|<Message>Request has expired<\/Message>/i.test(body)) {
      throw new Error('AVATAR_URL_EXPIRED')
    }
    throw new Error('AVATAR_UPLOAD_FAILED')
  }
}

export async function confirmAvatarUpload(input: AvatarUploadConfirmation, signal?: AbortSignal) {
  await apiClient.put<void>(endpoint, input, { signal })
}

export async function removeAvatar(signal?: AbortSignal) {
  await apiClient.delete<void>(endpoint, { signal })
}

// SigV4 uses UTC in YYYYMMDDTHHMMSSZ and an expiry in seconds.
export function getPresignedExpiry(value: string) {
  const url = URL.parse(value)
  const date = url?.searchParams.get('X-Amz-Date')
  const ttl = Number(url?.searchParams.get('X-Amz-Expires'))
  const parts = date?.match(/^(\d{4})(\d{2})(\d{2})T(\d{2})(\d{2})(\d{2})Z$/)
  if (!parts || !Number.isFinite(ttl) || ttl <= 0) return undefined
  const [, year, month, day, hour, minute, second] = parts
  return Date.parse(`${year}-${month}-${day}T${hour}:${minute}:${second}Z`) + ttl * 1000
}

export type ProfileMedia = 'avatar' | 'resume' | number

export async function createProfileMediaURL(
  target: ProfileMedia,
  sizeBytes: number,
  signal?: AbortSignal,
  demoRole?: Role,
) {
  const config = profileRequest(signal, demoRole)
  if (typeof target === 'number') {
    const input: components['schemas']['PhotoUploadURLRequest'] = { sizeBytes, position: target }
    return (await apiClient.post<AvatarUploadURL>('/me/profile/photos/upload-url', input, config))
      .data
  }
  const input: components['schemas']['ResumeUploadURLRequest'] = { sizeBytes }
  return (await apiClient.post<AvatarUploadURL>(`/me/profile/${target}/upload-url`, input, config))
    .data
}

function mediaPath(target: ProfileMedia) {
  return typeof target === 'number' ? `/me/profile/photos/${target}` : `/me/profile/${target}`
}

export async function confirmProfileMedia(
  target: ProfileMedia,
  objectKey: string,
  signal?: AbortSignal,
  demoRole?: Role,
) {
  const input: AvatarUploadConfirmation = { objectKey }
  await apiClient.put<void>(mediaPath(target), input, profileRequest(signal, demoRole))
}

export async function removeProfileMedia(
  target: ProfileMedia,
  signal?: AbortSignal,
  demoRole?: Role,
) {
  await apiClient.delete<void>(mediaPath(target), profileRequest(signal, demoRole))
}
