import { fileURLToPath, URL } from 'node:url'

import { defineConfig, loadEnv } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'
import { VitePWA } from 'vite-plugin-pwa'

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')

  return {
    plugins: [
      react(),
      tailwindcss(),

      VitePWA({
        strategies: 'generateSW',

        registerType: 'prompt',
        injectRegister: false,

        manifest: false,

        devOptions: {
          enabled: false,
        },

        workbox: {
          globPatterns: ['**/*.{js,css,html,png,jpg,jpeg,webp,svg,ico,woff2,webmanifest}'],

          globIgnores: ['**/mockServiceWorker.js'],

          cleanupOutdatedCaches: true,

          navigateFallback: '/index.html',

          navigateFallbackDenylist: [/^\/api(?:\/|$)/],
        },
      }),
    ],

    resolve: {
      alias: {
        '@': fileURLToPath(new URL('./src', import.meta.url)),
      },
    },

    server: {
      port: 5173,
      strictPort: true,

      proxy:
        mode === 'e2e'
          ? undefined
          : {
              '/api': {
                target: env.API_PROXY_TARGET || 'http://127.0.0.1:8080',
                changeOrigin: true,
              },
            },
    },
  }
})
