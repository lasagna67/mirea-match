import { defineConfig, devices } from '@playwright/test'

// Uses the running local Gateway and seeded accounts; no fixture server or MSW.
export default defineConfig({
  testDir: './e2e-real',
  fullyParallel: false,
  workers: 1,
  forbidOnly: Boolean(process.env.CI),
  reporter: [['list']],
  outputDir: 'test-results/real',
  use: { baseURL: 'http://localhost:5173' },
  projects: [{ name: 'Real Chromium', use: devices['Desktop Chrome'] }],
  webServer: {
    command: 'npm run dev -- --host localhost --port 5173 --strictPort',
    url: 'http://localhost:5173',
    reuseExistingServer: true,
    env: { VITE_API_MODE: 'real', API_PROXY_TARGET: 'http://127.0.0.1:8080' },
  },
})
