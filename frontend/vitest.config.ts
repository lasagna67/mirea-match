import { mergeConfig } from 'vite'
import { defineConfig } from 'vitest/config'

import viteConfig from './vite.config.ts'

export default defineConfig((context) =>
  mergeConfig(
    viteConfig(context),
    defineConfig({
      test: {
        environment: 'jsdom',
        environmentOptions: { jsdom: { url: 'http://localhost/' } },
        env: {
          VITE_ENABLE_MOCKS: 'true',
          VITE_API_URL: '/api/v1',
        },
        include: ['src/**/*.test.{ts,tsx}'],
        setupFiles: ['./src/app/testing/setup.ts'],
        restoreMocks: true,
        clearMocks: true,
        coverage: {
          provider: 'v8',
          reportOnFailure: true,
          reporter: ['text', 'html', 'lcov'],
          include: ['src/**/*.{ts,tsx}'],
          exclude: [
            'src/**/*.d.ts',
            'src/**/*.test.{ts,tsx}',
            'src/**/index.ts',
            'src/app/{mocks,testing}/**',
          ],
        },
      },
    }),
  ),
)
