export async function enableMocking() {
  if (!import.meta.env.DEV || import.meta.env.VITE_ENABLE_MOCKS !== 'true') {
    return
  }

  const { worker } = await import('./browser')

  await worker.start({
    onUnhandledRequest(request, print) {
      if (import.meta.env.MODE === 'e2e' && new URL(request.url).pathname.startsWith('/api/')) {
        print.error()
      }
    },
  })
}
