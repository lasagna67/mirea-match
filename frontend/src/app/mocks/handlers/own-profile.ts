import { http, HttpResponse } from 'msw'

import type { components } from '@/shared/api'

type OwnProfile = components['schemas']['OwnProfile']
type CatalogTerm = components['schemas']['CatalogTerm']
type ProfileReplace = components['schemas']['ProfileReplace']
type ProfilePatch = components['schemas']['ProfilePatch']
type ProfilePrivacyPatch = components['schemas']['ProfilePrivacyPatch']
type CatalogTermCreate = components['schemas']['CatalogTermCreate']

export const testTag: CatalogTerm = {
  id: 'cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc92',
  title: 'Go',
  scope: 'GLOBAL',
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
export function testOwnProfileHandlers(userId: string, initial?: OwnProfile) {
  const endpoint = '/api/v1/me/profile'
  let stored = initial
  const uploads = new Map<string, { bytes: number; uploaded: boolean }>()
  const storage = 'http://storage.example.test/profile-media'
  type UploadRequest = components['schemas']['AvatarUploadURLRequest']
  type UploadURL = components['schemas']['AvatarUploadURL']
  type Confirmation = components['schemas']['AvatarUploadConfirmation']
  const empty: OwnProfile = {
    userId,
    state: 'INCOMPLETE',
    avatarUrl: null,
    privacy: { discoveryEnabled: true, showAcademicGroup: false, profileAccess: 'MATCHES_ONLY' },
  }

  function write(changes: ProfilePatch) {
    const next = { ...empty, ...stored, ...changes }
    next.state =
      next.firstName?.trim() &&
      next.lastName?.trim() &&
      next.institute?.trim() &&
      next.academicGroup?.trim() &&
      next.course &&
      next.course >= 1 &&
      next.course <= 6
        ? 'COMPLETE'
        : 'INCOMPLETE'
    stored = next
    return next
  }

  return {
    get profile() {
      return stored ?? empty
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
        stored = { ...stored, avatarUrl: `${storage}/${objectKey}` }
        return new HttpResponse(null, { status: 204 })
      }),
      http.delete(`${endpoint}/avatar`, () => {
        if (!stored) return profileFailure(404)
        stored = { ...stored, avatarUrl: null }
        return new HttpResponse(null, { status: 204 })
      }),
      http.get(endpoint, () => HttpResponse.json(stored ?? empty)),
      http.put<never, ProfileReplace>(endpoint, async ({ request }) => {
        const status = stored ? 200 : 201
        return HttpResponse.json(write(await request.json()), { status })
      }),
      http.patch<never, ProfilePatch>(endpoint, async ({ request }) =>
        stored ? HttpResponse.json(write(await request.json())) : profileFailure(404),
      ),
      http.patch<never, ProfilePrivacyPatch>(`${endpoint}/privacy`, async ({ request }) => {
        if (!stored) return profileFailure(404)
        stored = { ...stored, privacy: { ...stored.privacy, ...(await request.json()) } }
        return HttpResponse.json(stored.privacy)
      }),
      ...(['tags', 'goals'] as const).flatMap((kind) => {
        const items = [kind === 'tags' ? testTag : testGoal]
        return [
          http.get(`/api/v1/${kind}`, ({ request }) => {
            const { searchParams } = new URL(request.url)
            if (searchParams.get('q') === '' || searchParams.get('cursor') === '') {
              return profileFailure(400)
            }
            const q = searchParams.get('q')?.toLowerCase() ?? ''
            const start = Number(searchParams.get('cursor') ?? 0)
            const limit = Number(searchParams.get('limit') ?? 20)
            const matching = items.filter(({ title }) => title.toLowerCase().includes(q))
            const end = start + limit
            return HttpResponse.json({
              items: matching.slice(start, end),
              nextCursor: end < matching.length ? String(end) : null,
            } satisfies components['schemas']['CatalogTermPage'])
          }),
          http.post<never, CatalogTermCreate>(`/api/v1/${kind}`, async ({ request }) => {
            const input = await request.json()
            const existing = items.find(
              ({ title }) => title.toLowerCase() === input.title.toLowerCase(),
            )
            if (existing) return HttpResponse.json(existing)
            const item: CatalogTerm = { ...input, id: crypto.randomUUID(), origin: 'USER' }
            items.push(item)
            return HttpResponse.json(item, { status: 201 })
          }),
        ]
      }),
    ],
  }
}
