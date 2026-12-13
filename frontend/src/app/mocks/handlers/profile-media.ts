import { http, HttpResponse } from 'msw'

import type { Role } from '@/entities/session'

import { mockProfiles } from '../data/profiles'
import { mockDemoRole, mockProfileError } from './catalog'

const endpoint = '/api/v1/me/profile'
const storage = '/mock-profile-media'
type Slot = number | 'resume'
type Upload = {
  role: Role
  slot: Slot
  size: number
  expiresAt: number
  data?: ArrayBuffer
  mime?: string
  confirmed?: boolean
}
export const mockProfileUploads = new Map<string, Upload>()
const invalid = () => mockProfileError(422, 'VALIDATION_FAILED', 'Некорректный файл или позиция')

async function createLink(request: Request, target: Slot | 'photos') {
  const role = mockDemoRole(request)
  if (!role) return mockProfileError(401, 'UNAUTHENTICATED', 'Необходимо войти в аккаунт')
  const body: unknown = await request.json().catch(() => null)
  if (
    !body ||
    typeof body !== 'object' ||
    !('sizeBytes' in body) ||
    typeof body.sizeBytes !== 'number' ||
    !Number.isInteger(body.sizeBytes) ||
    body.sizeBytes < 1 ||
    body.sizeBytes > 10 * 1024 * 1024
  )
    return invalid()
  const slot = target === 'photos' ? ('position' in body ? body.position : undefined) : target
  if (
    slot !== 'resume' &&
    (typeof slot !== 'number' ||
      ![1, 2, 3].includes(slot) ||
      slot > mockProfiles[role].photos.length + 1)
  )
    return invalid()
  const objectKey = crypto.randomUUID()
  mockProfileUploads.set(objectKey, {
    role,
    slot,
    size: body.sizeBytes,
    expiresAt: Date.now() + 15 * 60_000,
  })
  return HttpResponse.json({
    objectKey,
    uploadUrl: new URL(`${storage}/${objectKey}`, request.url).href,
  })
}

function detectMime(data: ArrayBuffer, slot: Slot) {
  const bytes = new Uint8Array(data)
  const text = new TextDecoder().decode(bytes.slice(0, 12))
  if (slot === 'resume') return text.startsWith('%PDF-') ? 'application/pdf' : undefined
  if (bytes[0] === 255 && bytes[1] === 216 && bytes[2] === 255) return 'image/jpeg'
  if (bytes[0] === 137 && text.slice(1, 4) === 'PNG') return 'image/png'
  if (text.startsWith('RIFF') && text.slice(8, 12) === 'WEBP') return 'image/webp'
}

function discard(url?: string | null) {
  if (url?.startsWith(`${storage}/`)) mockProfileUploads.delete(url.slice(storage.length + 1))
}

async function change(request: Request, slot: Slot, remove = false) {
  const role = mockDemoRole(request)
  if (!role) return mockProfileError(401, 'UNAUTHENTICATED', 'Необходимо войти в аккаунт')
  if (slot !== 'resume' && ![1, 2, 3].includes(slot)) return invalid()
  const profile = mockProfiles[role]
  if (remove) {
    if (slot === 'resume') {
      discard(profile.resumeUrl)
      profile.resumeUrl = null
    } else {
      discard(profile.photos[slot - 1])
      profile.photos.splice(slot - 1, 1)
      profile.photoIds.splice(slot - 1, 1)
    }
    return new HttpResponse(null, { status: 204 })
  }

  const body: unknown = await request.json().catch(() => null)
  if (
    !body ||
    typeof body !== 'object' ||
    !('objectKey' in body) ||
    typeof body.objectKey !== 'string'
  )
    return invalid()
  const upload = mockProfileUploads.get(body.objectKey)
  if (!upload?.data || upload.role !== role || upload.slot !== slot)
    return mockProfileError(404, 'NOT_FOUND', 'Файл не найден')
  if (upload.confirmed) return new HttpResponse(null, { status: 204 })
  if (!upload.mime || (slot !== 'resume' && slot > profile.photos.length + 1)) return invalid()
  const url = `${storage}/${body.objectKey}`
  if (slot === 'resume') {
    discard(profile.resumeUrl)
    profile.resumeUrl = url
  } else {
    discard(profile.photos[slot - 1])
    profile.photos[slot - 1] = url
    profile.photoIds[slot - 1] = body.objectKey
  }
  upload.confirmed = true
  return new HttpResponse(null, { status: 204 })
}

export const profileMediaHandlers = [
  http.post(`${endpoint}/avatar/upload-url`, ({ request }) => createLink(request, 1)),
  http.post(`${endpoint}/photos/upload-url`, ({ request }) => createLink(request, 'photos')),
  http.post(`${endpoint}/resume/upload-url`, ({ request }) => createLink(request, 'resume')),
  http.put(`${endpoint}/avatar`, ({ request }) => change(request, 1)),
  http.delete(`${endpoint}/avatar`, ({ request }) => change(request, 1, true)),
  http.put(`${endpoint}/photos/:position`, ({ request, params }) =>
    change(request, Number(params.position)),
  ),
  http.delete(`${endpoint}/photos/:position`, ({ request, params }) =>
    change(request, Number(params.position), true),
  ),
  http.put(`${endpoint}/resume`, ({ request }) => change(request, 'resume')),
  http.delete(`${endpoint}/resume`, ({ request }) => change(request, 'resume', true)),
  http.put(`${storage}/:key`, async ({ request, params }) => {
    const upload = mockProfileUploads.get(String(params.key))
    if (!upload || upload.confirmed || upload.expiresAt <= Date.now())
      return new HttpResponse(null, { status: 403 })
    const data = await request.arrayBuffer()
    if (data.byteLength !== upload.size) return new HttpResponse(null, { status: 400 })
    upload.mime = detectMime(data, upload.slot)
    upload.data = data
    return new HttpResponse(null)
  }),
  http.get(`${storage}/:key`, ({ params }) => {
    const upload = mockProfileUploads.get(String(params.key))
    return upload?.confirmed && upload.data && upload.mime
      ? new HttpResponse(upload.data, { headers: { 'Content-Type': upload.mime } })
      : new HttpResponse(null, { status: 404 })
  }),
]
