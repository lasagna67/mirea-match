import { execFileSync, spawn, spawnSync } from 'node:child_process'
import { mkdir, mkdtemp, rename, rm, writeFile } from 'node:fs/promises'
import path from 'node:path'

import { chromium, devices, expect } from '@playwright/test'

import { authCatalogScreens, screens as catalog, seedMock } from './screens.mjs'

const origins = {
  mock: `http://127.0.0.1:${process.env.UI_AUDIT_MOCK_PORT ?? '4176'}`,
  real: `http://localhost:${process.env.UI_AUDIT_REAL_PORT ?? '4177'}`,
}
const gateway = new URL(process.env.UI_AUDIT_GATEWAY ?? 'http://127.0.0.1:8080')
if (
  !['localhost', '127.0.0.1', '[::1]'].includes(gateway.hostname) ||
  gateway.username ||
  gateway.password ||
  !['http:', 'https:'].includes(gateway.protocol)
) {
  throw new Error('UI_AUDIT_GATEWAY должен указывать на локальный Gateway.')
}

const authRefinement = process.env.UI_AUDIT_SCOPE === 'auth'
const refinement = process.env.UI_AUDIT_SCOPE === 'responsive'
const outputName =
  process.env.UI_AUDIT_OUTPUT ??
  (authRefinement ? 'ui-audit-auth-after' : refinement ? 'ui-audit-responsive-after' : 'ui-audit')
if (!/^ui-audit(?:-[a-z0-9-]+)?$/.test(outputName)) throw new Error('Invalid UI_AUDIT_OUTPUT')
const archiveName = `mirea-match-${outputName}.zip`
const responsiveScreens = [
  'login',
  'onboarding',
  'profile',
  'events',
  'moderation',
  'chat-list',
  'chat-details',
]
const screens = refinement
  ? [
      {
        ...catalog.find(({ slug }) => slug === 'events'),
        directory: '00-desktop-navigation',
        name: 'Desktop navigation',
        desktopOnly: true,
      },
      ...catalog.filter(({ slug }) => responsiveScreens.includes(slug)),
    ]
  : authRefinement
    ? [
        ...catalog.filter(({ slug }) => ['login', 'onboarding'].includes(slug)),
        ...authCatalogScreens,
      ]
    : catalog
const standardTargets = {
  mobile: { ...devices['iPhone 14'], viewport: { width: 390, height: 844 } },
  desktop: { ...devices['Desktop Chrome'], viewport: { width: 1920, height: 1080 } },
}
const targets = refinement
  ? {
      'iphone-12-mini': { ...devices['iPhone 14'], viewport: { width: 375, height: 812 } },
      desktop: standardTargets.desktop,
      // Model the effective CSS viewport and pixel ratio of 130% browser zoom at Full HD.
      'desktop-130': {
        ...devices['Desktop Chrome'],
        viewport: { width: 1477, height: 831 },
        deviceScaleFactor: 1.3,
      },
    }
  : authRefinement
    ? {
        ...standardTargets,
        'iphone-12-mini': { ...devices['iPhone 14'], viewport: { width: 375, height: 812 } },
      }
    : standardTargets
const settings = {
  deviceScaleFactor: 1,
  locale: 'ru-RU',
  timezoneId: 'Europe/Moscow',
  reducedMotion: 'reduce',
}
const mockTime = '2027-01-10T12:00:00Z' // Same date as flows.spec.ts.
const timeout = 6500
const git = (...args) => execFileSync('git', args, { encoding: 'utf8' }).trim()
const manifest = {
  createdAt: new Date().toISOString(),
  git: {
    commit: git('rev-parse', 'HEAD'),
    workingTree: git('status', '--porcelain') ? 'dirty' : 'clean',
  },
  settings: { ...settings, browser: 'Chromium', mockTime },
  backend: {},
  captures: [],
  comparisons: [],
}

async function probe(url) {
  try {
    return await fetch(url, { signal: AbortSignal.timeout(2000), redirect: 'manual' })
  } catch {
    return null
  }
}

async function startVite(mode, servers) {
  const { hostname, port } = new URL(origins[mode])
  const server = spawn(
    process.execPath,
    [
      'node_modules/vite/bin/vite.js',
      '--mode',
      mode === 'mock' ? 'e2e' : 'ui-audit',
      '--host',
      hostname,
      '--port',
      port,
      '--strictPort',
    ],
    {
      env: {
        ...process.env,
        NODE_ENV: 'development',
        VITE_API_MODE: mode,
        VITE_ENABLE_QUERY_DEVTOOLS: 'false',
        API_PROXY_TARGET: gateway.origin,
      },
      stdio: ['ignore', 'pipe', 'pipe'],
    },
  )
  servers.push(server)
  await new Promise((resolve, reject) => {
    const startup = setTimeout(() => reject(new Error(`Vite (${mode}) не запустился.`)), 15000)
    const finish = (error) => {
      clearTimeout(startup)
      error ? reject(error) : resolve()
    }
    server.on('exit', () => finish(new Error(`Vite (${mode}) завершился. Проверьте порт ${port}.`)))
    server.on('error', () => finish(new Error(`Ошибка запуска Vite (${mode}).`)))
    server.stderr.resume()
    server.stdout.on('data', (chunk) => {
      if (chunk.toString().includes('Local:')) finish()
    })
  })
}

async function open(page, url) {
  const response = await page.goto(url, { waitUntil: 'domcontentloaded' })
  if (!response?.ok()) throw new Error('Vite не вернул страницу приложения.')
}

const login = (page) => page.getByRole('button', { name: 'Войти через МИРЭА' })
const loaders = '[aria-busy="true"], .animate-pulse, [role="status"][aria-label^="Загрузка"]'

async function waitForContent(page) {
  await expect(page.locator(loaders).filter({ visible: true })).toHaveCount(0, { timeout })
  await page
    .getByText(/^Загрузка(?:[\s.…]|$)/)
    .filter({ visible: true })
    .first()
    .waitFor({ state: 'hidden' })
  return page.evaluate(async () => {
    await document.fonts.ready
    const decoded = await Promise.all(
      [...document.images]
        .filter((img) => img.getClientRects().length)
        .map(async (img) => {
          img.loading = 'eager'
          return img.decode().then(
            () => true,
            () => false,
          )
        }),
    )
    return decoded.filter((loaded) => !loaded).length
  })
}

async function hideLoginIdentifiers(page) {
  const emails = ['STUDENT', 'TEACHER', 'ADMIN', 'ONBOARDING']
    .map((role) => process.env[`UI_AUDIT_${role}_EMAIL`]?.trim())
    .filter(Boolean)
  await page.evaluate((emails) => {
    const redact = (value) =>
      emails.reduce(
        (text, email) =>
          text.replace(new RegExp(RegExp.escape(email), 'gi'), 'audit@example.invalid'),
        value,
      )
    const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT)
    for (let node = walker.nextNode(); node; node = walker.nextNode()) {
      if (!node.parentElement?.closest('style, script')) {
        const updated = redact(node.data)
        if (updated !== node.data) node.data = updated
      }
    }
    for (const field of document.querySelectorAll('input[type="email"]')) {
      const updated = redact(field.value)
      if (updated !== field.value) field.value = updated
    }
  }, emails)
}

async function save(page, directory, basename, capture) {
  const hideDevtools = '.tsqd-parent-container, vite-plugin-devtools { display: none !important; }'
  const screenshot = {
    animations: 'disabled',
    caret: 'hide',
    scale: 'css',
    timeout,
    style: hideDevtools,
  }
  const mainOverflow = await page.locator('body').evaluate(() => {
    const main = document.querySelector('#main-content')
    return main ? main.scrollHeight > main.clientHeight + 1 : false
  })
  const documentOverflow = await page.evaluate(
    () => document.documentElement.scrollHeight > innerHeight + 1,
  )
  await mkdir(directory, { recursive: true })
  await page.screenshot({ ...screenshot, path: path.join(directory, basename + '.png') })
  capture.image = path.join(path.basename(directory), basename + '.png')
  if (mainOverflow || documentOverflow) {
    await page.screenshot({
      ...screenshot,
      path: path.join(directory, basename + '-full.png'),
      fullPage: true,
      // Both app shells constrain their main content to an internal scrolling pane.
      style:
        hideDevtools +
        (mainOverflow
          ? '#root > div:has(> #main-content) { height: auto !important; min-height: 100dvh; overflow: visible !important; } #main-content { overflow: visible !important; }'
          : ''),
    })
    capture.fullPageImage = path.join(path.basename(directory), basename + '-full.png')
  }
}

function actualRoute(screen, mode) {
  if (!screen.ids) return screen.route
  const [mockId, realVariable] = screen.ids
  const id =
    mode === 'mock'
      ? mockId
      : realVariable
        ? process.env['UI_AUDIT_' + realVariable]
        : 'ui-audit-placeholder'
  if (!id || !/^[\w-]+$/.test(id)) return null
  return screen.route.replace(/:\w+/, id)
}

async function newContext(browser, mode, viewport, theme) {
  const { defaultBrowserType: _browserType, ...device } = targets[viewport]
  const context = await browser.newContext({
    ...device,
    ...settings,
    deviceScaleFactor: viewport === 'desktop-130' ? 1.3 : 1,
    baseURL: origins[mode],
    colorScheme: theme,
  })
  await context.addInitScript((theme) => {
    localStorage.setItem('matcher-theme', JSON.stringify({ state: { theme }, version: 0 }))
  }, theme)
  return context
}

async function realLogin(page, role) {
  const email = process.env[`UI_AUDIT_${role}_EMAIL`]
  const password = process.env[`UI_AUDIT_${role}_PASSWORD`]
  if (!email || !password)
    return `Для ${role} не заданы данные синтетической учётной записи Auth Seed.`
  if (
    role === 'ONBOARDING' &&
    email.toLowerCase() === process.env.UI_AUDIT_STUDENT_EMAIL?.toLowerCase()
  ) {
    return 'Для onboarding нужна отдельная синтетическая учётная запись.'
  }
  await open(page, '/login')
  await page.getByLabel(/^(Университетская почта|Email)$/).fill(email)
  await page.getByLabel('Пароль', { exact: true }).fill(password)
  const [response] = await Promise.all([
    page.waitForResponse(
      (response) =>
        new URL(response.url()).pathname === '/api/v1/auth/login' &&
        response.request().method() === 'POST',
    ),
    login(page).click(),
  ])
  if (!response.ok()) return `Gateway отклонил вход для ${role} (HTTP ${response.status()}).`
  const { account } = await response.json()
  const onboarding = role === 'ONBOARDING'
  const valid =
    account?.roles.includes(onboarding ? 'STUDENT' : role) &&
    (onboarding
      ? account.profileState === 'INCOMPLETE'
      : role !== 'STUDENT' || account.profileState === 'COMPLETE')
  if (!valid) return 'Роль или состояние анкеты в ответе Gateway не соответствует сценарию.'
  await expect(page).not.toHaveURL(/\/login(?:[?#]|$)/, { timeout })
  await page.locator('main').waitFor()
  return null
}

async function captureVariant(browser, output, mode, viewport, theme, gatewayAvailable) {
  const sessions = new Map()
  try {
    for (const screen of screens) {
      if (screen.desktopOnly && viewport === 'iphone-12-mini') continue
      const capture = {
        screen: screen.name,
        directory: screen.directory,
        route: screen.route,
        role:
          screen.role === 'ONBOARDING'
            ? 'STUDENT'
            : (mode === 'mock' && screen.mockRole) || screen.role,
        account: screen.role === 'ONBOARDING' ? 'incomplete-profile' : undefined,
        apiMode: mode,
        viewport: {
          name: viewport,
          ...targets[viewport].viewport,
          deviceScaleFactor: viewport === 'desktop-130' ? 1.3 : 1,
        },
        theme,
        status: 'unavailable',
        image: null,
        reason: null,
        backendLimitations: [
          screen.limitation,
          screen.placeholder &&
            'В Real маршрут показывает заглушку, раздел не подключён к Gateway.',
          screen.unavailable?.real,
        ].filter(Boolean),
        dataDifferences:
          screen.role === 'GUEST' || screen.placeholder
            ? null
            : 'Mock использует демоданные. Real использует синтетические записи локального Gateway. Совпадение содержимого и количества записей не проверено.',
      }
      manifest.captures.push(capture)
      const route = actualRoute(screen, mode)
      const authenticated = screen.role !== 'GUEST'
      capture.reason =
        screen.unavailable?.[mode] ??
        (mode === 'real' && authenticated && !gatewayAvailable
          ? 'Локальный Gateway недоступен.'
          : null) ??
        (mode === 'real' && authenticated && process.env.UI_AUDIT_SYNTHETIC !== '1'
          ? 'Не подтверждено, что локальный стенд содержит только синтетические данные.'
          : null) ??
        (!route ? `Не задан синтетический идентификатор UI_AUDIT_${screen.ids[1]}.` : null)
      if (capture.reason) continue

      let context
      let stage = 'открытие браузера'
      try {
        let page
        if (mode === 'real' && authenticated) {
          stage = 'вход через Gateway'
          let session = sessions.get(screen.role)
          if (!session) {
            const realContext = await newContext(browser, mode, viewport, theme)
            session = {
              context: realContext,
              page: await realContext.newPage(),
              reason: 'Не удалось войти через Gateway.',
            }
            sessions.set(screen.role, session)
            session.page.setDefaultTimeout(timeout)
            session.reason = await realLogin(session.page, screen.role)
          }
          if (session.reason) {
            capture.reason = session.reason
            continue
          }
          page = session.page
        } else {
          context = await newContext(browser, mode, viewport, theme)
          page = await context.newPage()
          page.setDefaultTimeout(timeout)
        }

        stage = 'переход к маршруту'
        if (mode === 'mock') await page.clock.setFixedTime(new Date(mockTime))
        if (mode === 'mock' && authenticated) {
          await open(page, '/login')
          await page.getByLabel('Демоаккаунт').waitFor()
          await seedMock(page, screen.role)
          await page.getByLabel('Демоаккаунт').selectOption(capture.role.toLowerCase())
          await login(page).click()
          await page.waitForURL((url) => url.pathname !== '/login')
          // Keep the mock fixtures loaded while navigating to the requested route.
          await page.evaluate(async (route) => {
            const { router } = await import('/src/app/router/router.tsx')
            await router.navigate(route)
          }, route)
        } else {
          await open(page, route)
        }

        stage = 'проверка готовности экрана'
        const unavailable = page.getByRole('heading', { name: 'Сервис временно недоступен' })
        const ready =
          mode === 'real' && screen.placeholder
            ? page.getByText(screen.placeholder, { exact: true })
            : screen.ready?.(page, mode)
        if (mode === 'real' && screen.slug === 'login') {
          await ready.or(unavailable).waitFor()
          if (await unavailable.isVisible()) {
            capture.reason =
              'Проверка сессии через Gateway завершилась ошибкой, поэтому форма входа не открылась.'
            continue
          }
        }
        await ready?.waitFor()
        await expect(page.locator('html')).toHaveAttribute('data-theme', theme, { timeout })
        capture.failedImages = await waitForContent(page)
        if (screen.action && !(mode === 'real' && screen.placeholder)) {
          stage = 'открытие формы или секции'
          await screen.action(page, mode)
          capture.failedImages = await waitForContent(page)
        }
        if (new URL(page.url()).pathname !== route.split('?')[0]) {
          capture.reason = 'Приложение перенаправило браузер с запрошенного маршрута.'
          continue
        }
        if (screen.measure && !(mode === 'real' && screen.placeholder)) {
          capture.observations = await screen.measure(page, mode)
        }
        stage = 'запись PNG'
        if (mode === 'real' && authenticated) await hideLoginIdentifiers(page)
        await save(
          page,
          path.join(output, screen.directory),
          `${viewport}-${theme}-${mode}`,
          capture,
        )
        capture.status = mode === 'real' && screen.placeholder ? 'placeholder' : 'captured'
        console.log(`${mode} ${viewport} ${theme} ${screen.slug}`)
      } catch {
        capture.status = capture.image ? 'partial' : 'failed'
        capture.reason = `Сбой на этапе «${stage}». Интерфейс, синтетические данные или локальный сервис не соответствуют сценарию.`
        console.log(`${mode} ${viewport} ${theme} ${screen.slug}: ${capture.reason}`)
      } finally {
        await context?.close()
      }
    }
  } finally {
    await Promise.all([...sessions.values()].map(({ context }) => context.close()))
  }
}

async function comparisons(output) {
  const byImage = new Map(manifest.captures.map((entry) => [entry.image, entry]))
  const mockWithPairs = manifest.captures.filter(
    (entry) =>
      entry.apiMode === 'mock' &&
      entry.image &&
      byImage.has(entry.image.replace(/-mock\.png$/, '-real.png')),
  )
  if (!mockWithPairs.length) return
  const imageMagick =
    spawnSync('magick', ['-version'], { stdio: 'ignore' }).status === 0 ? 'magick' : 'convert'
  const font = execFileSync('fc-match', ['--format', '%{file}', 'sans-serif'], {
    encoding: 'utf8',
  }).trim()
  if (!font) throw new Error('Для подписей нужен доступный шрифт sans-serif.')
  for (const mock of mockWithPairs) {
    const real = byImage.get(mock.image.replace(/-mock\.png$/, '-real.png'))
    if (!real) continue
    for (const kind of ['image', 'fullPageImage']) {
      if (!mock[kind] || !real[kind]) continue
      const relative = path.join(
        mock.directory,
        'comparisons',
        path.basename(mock[kind]).replace('-mock', ''),
      )
      const target = path.join(output, relative)
      await mkdir(path.dirname(target), { recursive: true })
      execFileSync(imageMagick, [
        '-regard-warnings',
        '(',
        path.join(output, mock[kind]),
        '-background',
        '#f1f3f5',
        '-gravity',
        'north',
        '-splice',
        '0x32',
        '-font',
        font,
        '-pointsize',
        '16',
        '-fill',
        '#20242a',
        '-annotate',
        '+0+6',
        'Mock',
        ')',
        '(',
        path.join(output, real[kind]),
        '-background',
        '#f1f3f5',
        '-gravity',
        'north',
        '-splice',
        '0x32',
        '-font',
        font,
        '-pointsize',
        '16',
        '-fill',
        '#20242a',
        '-annotate',
        '+0+6',
        'Real',
        ')',
        '-gravity',
        'north',
        '+append',
        target,
      ])
      manifest.comparisons.push({ mock: mock[kind], real: real[kind], image: relative })
    }
  }
}

async function build() {
  const servers = []
  const artifacts = path.resolve('artifacts')
  await mkdir(artifacts, { recursive: true })
  const staging = await mkdtemp(path.join(artifacts, '.ui-audit-'))
  const output = path.join(staging, outputName)
  let browser
  try {
    await mkdir(output)
    const health = await probe(new URL('/health', gateway))
    const ready = health?.ok ? await probe(new URL('/ready', gateway)) : null
    manifest.backend = {
      health: health?.status ?? 'unreachable',
      readiness: ready?.status ?? 'unknown',
    }
    await startVite('mock', servers)
    if (process.env.UI_AUDIT_REUSE_REAL === '1') {
      const config = await probe(new URL('/src/shared/config/env.ts', origins.real))
      if (!config?.ok || !/"VITE_API_MODE":\s*"real"/.test(await config.text())) {
        throw new Error('Vite Real должен работать с VITE_API_MODE=real.')
      }
    } else {
      await startVite('real', servers)
    }
    browser = await chromium.launch()
    for (const viewport of Object.keys(targets)) {
      for (const theme of ['light', 'dark']) {
        for (const mode of ['mock', 'real']) {
          await captureVariant(browser, output, mode, viewport, theme, Boolean(health?.ok))
        }
      }
    }
    for (const capture of manifest.captures) {
      if (!capture.observations) continue
      const peer = manifest.captures.find(
        (entry) =>
          entry.screen === capture.screen &&
          entry.apiMode !== capture.apiMode &&
          entry.theme === capture.theme &&
          entry.viewport.name === capture.viewport.name,
      )
      if (peer?.observations)
        capture.dataDifferences = {
          mock: capture.apiMode === 'mock' ? capture.observations : peer.observations,
          real: capture.apiMode === 'real' ? capture.observations : peer.observations,
        }
    }
    await comparisons(output)
    const fields = [
      'Что нравится в Mock',
      'Что не нравится в Real',
      'Что необходимо сохранить',
      'Что необходимо изменить',
      'Mobile замечания',
      'Desktop замечания',
      'Приоритет',
    ]
    const feedback = screens
      .map((screen) => `## ${screen.name}\n\n${fields.map((field) => `- **${field}**\n`).join('')}`)
      .join('\n')
    await writeFile(path.join(output, 'feedback.md'), '# Ревью интерфейса\n\n' + feedback)
    await writeFile(path.join(output, 'manifest.json'), JSON.stringify(manifest, null, 2) + '\n')
    const images = manifest.captures
      .flatMap((entry) => [entry.image, entry.fullPageImage])
      .filter(Boolean)
    const captured = new Set(
      manifest.captures.filter((entry) => entry.image).map((entry) => entry.screen),
    ).size
    await writeFile(
      path.join(output, 'README.md'),
      `# Визуальный аудит Mirea Match\n\nЭкранов со снимками — ${captured} из ${screens.length}. Исходных PNG — ${images.length}. Сравнений — ${manifest.comparisons.length}.\n\nВ каждом сравнении Mock слева, Real справа. Снимки в исходном разрешении. Значения email для входа в Real заменены на нейтральное отображение перед съёмкой. Суффикс \`-full\` означает снимок всей страницы. Для страниц с внутренней прокруткой полная версия разворачивает прокручиваемую область.\n\nСтатусы, пропуски и ограничения перечислены в \`manifest.json\`. Шаблон для замечаний — \`feedback.md\`. Для повторного запуска используйте \`npm run ui:audit\`.\n`,
    )
    const files = [
      'manifest.json',
      'README.md',
      'feedback.md',
      ...images,
      ...manifest.comparisons.map(({ image }) => image),
    ]
    execFileSync('zip', ['-q', archiveName, ...files.map((file) => outputName + '/' + file)], {
      cwd: staging,
    })
    await rm(path.join(artifacts, outputName), { recursive: true, force: true })
    await rename(output, path.join(artifacts, outputName))
    await rename(path.join(staging, archiveName), path.join(artifacts, archiveName))
    console.log(
      `Экранов: ${captured}; исходных PNG: ${images.length}; сравнений: ${manifest.comparisons.length}`,
    )
    if (manifest.captures.some((entry) => entry.status === 'failed' || entry.status === 'partial'))
      process.exitCode = 1
  } finally {
    await browser?.close()
    for (const server of servers) server.kill()
    await rm(staging, { recursive: true, force: true })
  }
}

// Keep diagnostics free of browser errors, request metadata and credentials.
await build().catch((error) => {
  console.error(
    error instanceof Error && error.message.startsWith('Vite')
      ? error.message
      : 'Не удалось завершить аудит. Проверьте Chromium, ImageMagick, zip и доступ к artifacts.',
  )
  process.exitCode = 1
})
