export type ApiMode = 'mock' | 'hybrid' | 'real'

export function resolveApiMode(dev: boolean, configuredMode?: string): ApiMode {
  if (!dev || configuredMode === 'real') {
    return 'real'
  }

  return configuredMode === 'hybrid' ? 'hybrid' : 'mock'
}

const apiMode = resolveApiMode(import.meta.env.DEV, import.meta.env.VITE_API_MODE)

export const env = {
  apiUrl: '/api/v1',
  apiMode,
  enableMocks: apiMode !== 'real',
} as const
