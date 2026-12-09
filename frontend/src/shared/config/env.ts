export const env = {
  apiUrl: import.meta.env.VITE_API_URL || '/api/v1',

  enableMocks: import.meta.env.DEV && import.meta.env.VITE_ENABLE_MOCKS === 'true',
} as const
