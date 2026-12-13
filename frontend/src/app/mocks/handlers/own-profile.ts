import { http, HttpResponse } from 'msw'
import { validateProfileContacts } from '@/entities/profile'

import { createCatalogHandlers } from './catalog'

import type { components } from '@/shared/api'

type OwnProfile = components['schemas']['OwnProfile']
type CatalogTerm = components['schemas']['CatalogTerm']
type ProfileReplace = components['schemas']['ProfileReplace']
type ProfilePatch = components['schemas']['ProfilePatch']
type ProfilePrivacyPatch = components['schemas']['ProfilePrivacyPatch']

export const testTag: components['schemas']['Tag'] = {
  id: 'cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc92',
  title: 'Go',
  type: 'SKILL',
  scope: 'GLOBAL',
}
export const testInterest: components['schemas']['Tag'] = {
  id: 'cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc91',
  title: 'IT',
  scope: 'GLOBAL',
  type: 'INTEREST',
}

export const testGoal: CatalogTerm = {
  id: 'cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc93',
  title: 'Найти команду',
  scope: 'GLOBAL',
}

export function profileFailure(status: number, fields?: components['schemas']['ErrorField'][]) {
  return HttpResponse.json(
    {
      error: {
        code: 'PROFILE_ERROR',
        message: 'Ошибка сервиса анкет',
        requestId: 'test-profile',
        fields,
      },
    },
    { status },
  )
}

// Contract fixtures for real-mode tests. Demo handlers keep the demo DTO.
export function testOwnProfileHandlers(
  userId: string,
  initial?: Partial<OwnProfile>,
  photos: OwnProfile['photos'] = [],
) {
  const endpoint = '/api/v1/me/profile'

  const uploads = new Map<string, { bytes: number; uploaded: boolean }>()
  const storage = 'http://storage.example.test/profile-media'
  type UploadRequest = components['schemas']['AvatarUploadURLRequest']
  type UploadURL = components['schemas']['AvatarUploadURL']
  type Confirmation = components['schemas']['AvatarUploadConfirmation']
  const empty: OwnProfile = {
    userId,
    state: 'INCOMPLETE',
    avatarUrl: null,
    photos: [],
    telegram: null,
    portfolioUrl: null,
    resumeUrl: null,
    universityManagedFields: ['firstName', 'lastName', 'institute', 'course', 'academicGroup'],
    firstName: 'Анна',
    lastName: 'Петрова',
    institute: 'ИИТ',
    course: 2,
    academicGroup: 'ИКБО-10-25',
    privacy: { discoveryEnabled: true, showAcademicGroup: false, profileAccess: 'MATCHES_ONLY' },
  }

  let stored: OwnProfile | undefined = initial ? { ...empty, ...initial } : undefined
  let stagedPhotos = stored?.photos ?? photos

  function write(changes: ProfilePatch, replace = false) {
    const next = {
      ...empty,
      ...stored,
      ...(replace ? { bio: '', telegram: null, portfolioUrl: null, interestedEventIds: [] } : {}),
      photos: stagedPhotos,
      avatarUrl: stagedPhotos[0]?.url ?? stored?.avatarUrl ?? null,
      ...changes,
    }
    next.state =
      next.bio?.trim() &&
      next.photos.length &&
      next.tagIds?.includes(testInterest.id) &&
      next.tagIds.includes(testTag.id)
        ? 'COMPLETE'
        : 'INCOMPLETE'
    stored = next
    return next
  }

  return {
    get profile() {
      return stored ?? { ...empty, photos: stagedPhotos, avatarUrl: stagedPhotos[0]?.url ?? null }
    },
    handlers: [
      http.post<never, UploadRequest>(`${endpoint}/avatar/upload-url`, async ({ request }) => {
        const { sizeBytes } = await request.json()
        if (!Number.isInteger(sizeBytes) || sizeBytes < 1 || sizeBytes > 10485760) {
          return profileFailure(422)
        }
        const objectKey = `avatars/user-${userId}/${crypto.randomUUID()}`
        uploads.set(objectKey, { bytes: sizeBytes, uploaded: false })
        return HttpResponse.json({
          objectKey,
          uploadUrl: `${storage}/${objectKey}?signature=fixture`,
        } satisfies UploadURL)
      }),
      http.put(`${storage}/avatars/:owner/:token`, async ({ request, params }) => {
        const upload = uploads.get(`avatars/${params.owner}/${params.token}`)
        if (!upload) return new HttpResponse(null, { status: 403 })
        if ((await request.arrayBuffer()).byteLength !== upload.bytes) {
          return new HttpResponse(null, { status: 400 })
        }
        upload.uploaded = true
        return new HttpResponse(null)
      }),
      http.put<never, Confirmation>(`${endpoint}/avatar`, async ({ request }) => {
        const { objectKey } = await request.json()
        if (!stored || !uploads.get(objectKey)?.uploaded) return profileFailure(404)
        const url = `${storage}/${objectKey}`
        stagedPhotos = [{ id: crypto.randomUUID(), position: 1, url }, ...stagedPhotos.slice(1)]
        stored = { ...stored, avatarUrl: url, photos: stagedPhotos }
        return new HttpResponse(null, { status: 204 })
      }),
      http.delete(`${endpoint}/avatar`, () => {
        if (!stored) return profileFailure(404)
        stagedPhotos = stagedPhotos
          .slice(1)
          .map((photo, index) => ({ ...photo, position: index + 1 }))
        stored = { ...stored, avatarUrl: stagedPhotos[0]?.url ?? null, photos: stagedPhotos }
        return new HttpResponse(null, { status: 204 })
      }),
      http.get(endpoint, () =>
        HttpResponse.json(
          stored ?? { ...empty, photos: stagedPhotos, avatarUrl: stagedPhotos[0]?.url ?? null },
        ),
      ),
      http.put<never, ProfileReplace>(endpoint, async ({ request }) => {
        const status = stored ? 200 : 201
        const changes = await request.json()
        const errors = validateProfileContacts(changes)
        if (Object.keys(errors).length)
          return profileFailure(
            422,
            Object.entries(errors).map(([field, message]) => ({
              field,
              code: 'INVALID_VALUE',
              message,
            })),
          )
        return HttpResponse.json(write(changes, true), { status })
      }),
      http.patch<never, ProfilePatch>(endpoint, async ({ request }) => {
        if (!stored) return profileFailure(404)
        const changes = await request.json()
        const errors = validateProfileContacts(changes)
        if (Object.keys(errors).length)
          return profileFailure(
            422,
            Object.entries(errors).map(([field, message]) => ({
              field,
              code: 'INVALID_VALUE',
              message,
            })),
          )
        return HttpResponse.json(write(changes))
      }),
      http.patch<never, ProfilePrivacyPatch>(`${endpoint}/privacy`, async ({ request }) => {
        if (!stored) return profileFailure(404)
        stored = { ...stored, privacy: { ...stored.privacy, ...(await request.json()) } }
        return HttpResponse.json(stored.privacy)
      }),
      ...createCatalogHandlers(
        { tags: [testInterest, testTag], goals: [testGoal] },
        () => 'student',
      ),
    ],
  }
}
