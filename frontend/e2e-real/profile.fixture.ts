import { expect, test as base } from '@playwright/test'
import type { APIRequestContext, BrowserContext } from '@playwright/test'
import type { components } from '../src/shared/api/generated/schema.d.ts'

type OwnProfile = components['schemas']['OwnProfile']
type Media = { bytes: Buffer; type: string }
const origin = 'http://localhost:5173'
const writable = (p: OwnProfile) => ({
  bio: p.bio ?? '',
  telegram: p.telegram,
  portfolioUrl: p.portfolioUrl,
  tagIds: p.tagIds ?? [],
  goalIds: p.goalIds ?? [],
  interestedEventIds: p.interestedEventIds ?? [],
})
const key = (url: string | null | undefined) => (url ? new URL(url).pathname : null)

export class ProfileSession {
  readonly context: BrowserContext
  private csrf: string

  constructor(context: BrowserContext, csrf: string) {
    this.context = context
    this.csrf = csrf
  }
  async send(method: string, path: string, data?: unknown) {
    return this.context.request.fetch(`/api/v1${path}`, {
      method,
      data,
      headers: { Origin: origin, 'X-CSRF-Token': this.csrf },
    })
  }
  async own(): Promise<OwnProfile> {
    const response = await this.send('GET', '/me/profile')
    expect(response.status()).toBe(200)
    return response.json()
  }
  async upload(target: number | 'resume', media: Media) {
    const path = target === 'resume' ? '/me/profile/resume' : '/me/profile/photos'
    const signed = await this.send('POST', `${path}/upload-url`, {
      sizeBytes: media.bytes.length,
      ...(typeof target === 'number' ? { position: target } : {}),
    })
    expect(signed.status()).toBe(200)
    const { uploadUrl, objectKey } = await signed.json()
    const uploaded = await this.context.request.put(uploadUrl, {
      data: media.bytes,
      headers: { 'Content-Type': media.type },
    })
    expect(uploaded.status()).toBe(200)
    const confirmed = await this.send('PUT', target === 'resume' ? path : `${path}/${target}`, {
      objectKey,
    })
    expect(confirmed.status()).toBe(204)
  }
  async restore(snapshot: OwnProfile, photos: Media[], resume?: Media) {
    const me = await this.send('GET', '/me')
    expect(me.status()).toBe(200)
    this.csrf = (await me.json()).csrfToken
    const current = await this.own()
    if (
      JSON.stringify(current.photos.map((p) => key(p.url))) !==
      JSON.stringify(snapshot.photos.map((p) => key(p.url)))
    ) {
      for (const photo of [...current.photos].reverse())
        expect((await this.send('DELETE', `/me/profile/photos/${photo.position}`)).status()).toBe(
          204,
        )
      for (const [index, photo] of photos.entries()) await this.upload(index + 1, photo)
    }
    if (key(current.resumeUrl) !== key(snapshot.resumeUrl)) {
      if (current.resumeUrl)
        expect((await this.send('DELETE', '/me/profile/resume')).status()).toBe(204)
      if (resume) await this.upload('resume', resume)
    }
    if (JSON.stringify(writable(current)) !== JSON.stringify(writable(snapshot)))
      expect((await this.send('PATCH', '/me/profile', writable(snapshot))).status()).toBe(200)
    if (JSON.stringify(current.privacy) !== JSON.stringify(snapshot.privacy))
      expect((await this.send('PATCH', '/me/profile/privacy', snapshot.privacy)).status()).toBe(200)
    const restored = await this.own()
    expect(writable(restored)).toEqual(writable(snapshot))
    expect(restored.privacy).toEqual(snapshot.privacy)
    expect(restored.state).toBe(snapshot.state)
    expect(restored.photos).toHaveLength(snapshot.photos.length)
    for (const field of ['firstName', 'lastName', 'institute', 'course', 'academicGroup'] as const)
      expect(restored[field]).toEqual(snapshot[field])
    for (const [i, photo] of restored.photos.entries())
      expect(await (await this.context.request.get(photo.url)).body()).toEqual(photos[i].bytes)
    if (resume && restored.resumeUrl)
      expect(await (await this.context.request.get(restored.resumeUrl)).body()).toEqual(
        resume.bytes,
      )
  }
}

async function backup(request: APIRequestContext, url: string): Promise<Media> {
  const response = await request.get(url)
  expect(response.status()).toBe(200)
  return {
    bytes: await response.body(),
    type: response.headers()['content-type'] ?? 'application/octet-stream',
  }
}

export const test = base.extend<{ profile: ProfileSession; seedAccount: string }>({
  seedAccount: ['student3', { option: true }],
  profile: async ({ page, context, seedAccount }, runFixture) => {
    await page.goto('/login')
    await page.getByLabel('Университетская почта').fill(`${seedAccount}@dev.mirea.test`)
    await page.getByLabel('Пароль', { exact: true }).fill('DevMatch2026!')
    const login = page.waitForResponse((r) => new URL(r.url()).pathname === '/api/v1/auth/login')
    await page.getByRole('button', { name: 'Войти через МИРЭА' }).click()
    const response = await login
    expect(response.status()).toBe(200)
    expect(response.fromServiceWorker()).toBe(false)
    const session = new ProfileSession(context, (await response.json()).csrfToken)
    const snapshot = await session.own()
    const photos = await Promise.all(snapshot.photos.map((p) => backup(context.request, p.url)))
    const resume = snapshot.resumeUrl
      ? await backup(context.request, snapshot.resumeUrl)
      : undefined
    try {
      await runFixture(session)
    } finally {
      await page.goto('about:blank')
      try {
        await session.restore(snapshot, photos, resume)
      } finally {
        expect((await session.send('POST', '/auth/logout')).status()).toBe(204)
      }
    }
  },
})
export { expect } from '@playwright/test'
