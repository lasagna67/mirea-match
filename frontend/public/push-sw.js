/* Push never displays account data: delivery can outlive a session or account switch. */
self.addEventListener('push', (event) => {
  event.waitUntil(
    self.registration.showNotification('Matcher', {
      body: 'Откройте приложение, чтобы проверить уведомления.',
      icon: '/icons/icon-192.png',
      tag: 'matcher-notifications',
      data: { url: '/notifications' },
    }),
  )
})

self.addEventListener('notificationclick', (event) => {
  event.notification.close()
  event.waitUntil(
    (async () => {
      const url = new URL('/notifications', self.location.origin).href
      const windows = await self.clients.matchAll({ type: 'window', includeUncontrolled: true })
      const client = windows.find((item) => new URL(item.url).origin === self.location.origin)
      if (client) {
        await client.navigate(url)
        await client.focus()
      } else {
        await self.clients.openWindow(url)
      }
    })(),
  )
})
