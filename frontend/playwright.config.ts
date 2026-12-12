import { defineConfig, devices } from '@playwright/test'

const baseURL = 'http://127.0.0.1:4173'
const authBaseURL = 'http://localhost:4174'
const responsive = '**/responsive.spec.ts'

export default defineConfig({
  testDir: './e2e',
  fullyParallel: true,
  forbidOnly: Boolean(process.env.CI),
  workers: 2,
  reporter: [['list'], ['html', { open: 'never' }]],
  use: {
    baseURL,
    trace: 'retain-on-failure',
  },
  projects: [
    {
      name: 'Desktop Chromium',
      testIgnore: responsive,
      use: { ...devices['Desktop Chrome'], viewport: { width: 1440, height: 900 } },
    },
    {
      name: 'iPhone 14 (Chromium)',
      testIgnore: responsive,
      use: { ...devices['iPhone 14'], defaultBrowserType: 'chromium' },
    },
    { name: 'Responsive Chromium', testMatch: responsive },
    ...(process.env.PLAYWRIGHT_WEBKIT === '1'
      ? [{ name: 'Desktop WebKit', testMatch: '**/auth.spec.ts', use: devices['Desktop Safari'] }]
      : []),
    ...(process.env.PLAYWRIGHT_RESPONSIVE_WEBKIT === '1'
      ? [
          {
            name: 'Responsive WebKit',
            testMatch: responsive,
            use: { browserName: 'webkit' as const, ignoreHTTPSErrors: true },
          },
        ]
      : []),
  ],
  webServer: [
    {
      command: 'node e2e/fixtures/auth-backend.mjs',
      url: 'http://127.0.0.1:4175/health',
    },
    {
      command:
        'npm run dev -- --mode auth-e2e --host localhost --port 4174 --strictPort --bypass-lock',
      url: authBaseURL,
      env: {
        NODE_ENV: 'development',
        VITE_API_MODE: 'real',
        API_PROXY_TARGET: 'http://127.0.0.1:4175',
        VITE_ENABLE_QUERY_DEVTOOLS: 'false',
      },
    },
    {
      command: 'npm run dev -- --mode e2e --host 127.0.0.1 --port 4173 --strictPort --bypass-lock',
      url: baseURL,
      env: {
        NODE_ENV: 'development',
        // Override any real mode in .env.local and exercise the development default.
        VITE_API_MODE: '',
        API_PROXY_TARGET: 'http://127.0.0.1:4175',
        VITE_ENABLE_QUERY_DEVTOOLS: 'false',
      },
    },
    ...(process.env.PLAYWRIGHT_RESPONSIVE_WEBKIT === '1'
      ? [
          {
            command: 'node e2e/fixtures/https-proxy.mjs',
            url: 'https://localhost:4179',
            ignoreHTTPSErrors: true,
          },
        ]
      : []),
  ],
})
