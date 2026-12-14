import { execFile, spawn } from 'node:child_process'
import { randomUUID } from 'node:crypto'
import { createServer } from 'node:net'
import { promisify } from 'node:util'
import { expect, test as base } from '@playwright/test'
import type { APIResponse, BrowserContext, Page } from '@playwright/test'
import type { components } from '../src/shared/api/generated/schema.d.ts'

const run = promisify(execFile)
type Receipt = components['schemas']['ReportReceipt']
const uuid = (id: string) => {
  if (!/^[\da-f]{8}-(?:[\da-f]{4}-){3}[\da-f]{12}$/i.test(id))
    throw new Error('Invalid fixture UUID')
  return `'${id}'::uuid`
}
async function sql(query: string) {
  const result = await run(
    'docker',
    [
      'compose',
      'exec',
      '-T',
      'postgres',
      'psql',
      '-v',
      'ON_ERROR_STOP=1',
      '-U',
      'postgres',
      '-d',
      'moderation_db',
      '-qAtc',
      query,
    ],
    { cwd: '../backend' },
  )
  return result.stdout.trim()
}
const fingerprint = () =>
  sql(
    `SELECT count(*)||':'||md5(coalesce(string_agg(row_to_json(r)::text, '' ORDER BY id),'')) FROM reports r`,
  )

export type ModerationActor = {
  context: BrowserContext
  page: Page
  userId: string
  send: (method: string, path: string, data?: unknown) => Promise<APIResponse>
}

export const test = base.extend<
  {
    moderation: {
      origin: string
      prefix: string
      actor: (name: string) => Promise<ModerationActor>
      create: (actor: ModerationActor, target: string, text: string) => Promise<Receipt>
    }
  },
  { moderationServer: string }
>({
  // The production Gateway owns an in-memory limiter. A separate instance preserves
  // the existing process's user limits while exercising the same backend and rules.
  moderationServer: [
    // eslint-disable-next-line no-empty-pattern
    async ({}, provide) => {
      const port = await new Promise<number>((resolve, reject) => {
        const server = createServer()
        server.on('error', reject)
        server.listen(0, '127.0.0.1', () => {
          const address = server.address()
          if (!address || typeof address === 'string') throw new Error('No frontend port')
          server.close(() => resolve(address.port))
        })
      })
      const origin = `http://localhost:${port}`
      const name = `real-moderation-${randomUUID()}`
      let vite: ReturnType<typeof spawn> | undefined
      let started = false
      try {
        await run(
          'docker',
          [
            'compose',
            'run',
            '-d',
            '--rm',
            '--no-deps',
            '--name',
            name,
            '-p',
            '127.0.0.1::8080',
            '-e',
            `API_GATEWAY_AUTH_ALLOWED_ORIGINS=${origin}`,
            'api-gateway',
          ],
          { cwd: '../backend' },
        )
        started = true
        const mapped = await run('docker', ['port', name, '8080/tcp'])
        const apiPort = mapped.stdout.trim().match(/:(\d+)$/)?.[1]
        if (!apiPort) throw new Error('Isolated Gateway did not publish a port')
        const target = `http://127.0.0.1:${apiPort}`
        await expect
          .poll(async () => {
            try {
              return (await fetch(`${target}/ready`)).status
            } catch {
              return 0
            }
          })
          .toBe(200)
        let viteOutput = ''
        vite = spawn(
          process.execPath,
          [
            'node_modules/vite/bin/vite.js',
            '--host',
            'localhost',
            '--port',
            String(port),
            '--strictPort',
            '--bypass-lock',
          ],
          {
            detached: true,
            stdio: ['ignore', 'pipe', 'pipe'],
            env: { ...process.env, VITE_API_MODE: 'real', API_PROXY_TARGET: target },
          },
        )
        const captureOutput = (data: Buffer) => {
          viteOutput = (viteOutput + data.toString()).slice(-4000)
        }
        vite.stdout?.on('data', captureOutput)
        vite.stderr?.on('data', captureOutput)
        await expect
          .poll(async () => {
            if (vite?.exitCode !== null) return viteOutput
            try {
              return (await fetch(origin)).status
            } catch {
              return 0
            }
          })
          .toBe(200)
        await provide(origin)
      } finally {
        if (vite?.pid) {
          const exited = new Promise<void>((resolve) => vite!.once('exit', () => resolve()))
          if (vite.exitCode === null) {
            process.kill(-vite.pid, 'SIGTERM')
            await exited
          }
        }
        if (started) await run('docker', ['stop', name])
      }
    },
    { scope: 'worker' },
  ],
  moderation: async ({ browser, moderationServer: origin }, provide) => {
    const prefix = `Real Moderation ${randomUUID().slice(0, 8)}`
    const actors = new Map<string, ModerationActor>()
    const created = new Map<string, string>()
    const pending: Promise<void>[] = []
    const baseline = await fingerprint()
    const track = async (response: APIResponse, reporter: string) => {
      if (response.status() === 201) {
        const receipt: Receipt = await response.json()
        created.set(receipt.reportId, reporter)
      }
    }
    const actor = async (name: string) => {
      const existing = actors.get(name)
      if (existing) return existing
      const context = await browser.newContext({ baseURL: origin })
      const login = await context.request.post('/api/v1/auth/login', {
        data: { email: `${name}@dev.mirea.test`, password: 'DevMatch2026!' },
        headers: { Origin: origin },
      })
      expect(login.status()).toBe(200)
      const info = await login.json()
      const page = await context.newPage()
      const current: ModerationActor = {
        context,
        page,
        userId: info.account.userId,
        send: async (method, path, data) => {
          const response = await context.request.fetch(`/api/v1${path}`, {
            method,
            data,
            headers: { Origin: origin, 'X-CSRF-Token': info.csrfToken },
          })
          if (method === 'POST' && path === '/reports') await track(response, info.account.userId)
          return response
        },
      }
      actors.set(name, current)
      page.on('response', (response) => {
        if (new URL(response.url()).pathname !== '/api/v1/reports' || response.status() !== 201)
          return
        pending.push(
          response.json().then((receipt: Receipt) => {
            created.set(receipt.reportId, info.account.userId)
          }),
        )
      })
      return current
    }
    try {
      await provide({
        origin,
        prefix,
        actor,
        create: async (reporter, target, text) => {
          const response = await reporter.send('POST', '/reports', {
            targetUserId: target,
            reasonCode: 'spam',
            description: `${prefix} ${text}`,
          })
          expect(response.status()).toBe(201)
          return response.json()
        },
      })
    } finally {
      try {
        for (const current of actors.values()) await current.page.goto('about:blank')
        await Promise.all(pending)
        for (const [id, reporter] of created) {
          const deleted = await sql(
            `DELETE FROM reports WHERE id=${uuid(id)} AND reporter_id=${uuid(reporter)} AND (left(description,${prefix.length})='${prefix}' OR description='') RETURNING id`,
          )
          expect.soft(deleted).toBe(id)
        }
        expect(await fingerprint()).toBe(baseline)
      } finally {
        for (const current of actors.values()) await current.context.close()
      }
    }
  },
})
export { expect } from '@playwright/test'
