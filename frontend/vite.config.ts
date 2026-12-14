import { fileURLToPath, URL } from 'node:url'

import { defineConfig, loadEnv } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'
import { VitePWA } from 'vite-plugin-pwa'

export default defineConfig(({ command, mode, isPreview }) => {
  const env = loadEnv(mode, process.cwd(), '')
  const apiTarget = env.API_PROXY_TARGET || 'http://127.0.0.1:8080'
  const enableProxy = isPreview || env.VITE_API_MODE === 'real' || env.VITE_API_MODE === 'hybrid'

  return {
    define: command === 'build' ? { 'import.meta.env.VITE_API_MODE': JSON.stringify('real') } : {},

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
          importScripts: ['/push-sw.js'],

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

      proxy: enableProxy
        ? {
            '/api/v1/ws/chat': {
              target: apiTarget,
              changeOrigin: true,
              ws: true,
            },
            '/api': {
              target: apiTarget,
              changeOrigin: true,
            },
          }
        : undefined,
    },
  }
})
