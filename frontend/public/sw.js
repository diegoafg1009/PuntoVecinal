// Shows the push notifications of Punto Vecinal and opens the report they point to.
self.addEventListener('install', () => self.skipWaiting())
self.addEventListener('activate', event => event.waitUntil(self.clients.claim()))

self.addEventListener('push', (event) => {
  let data = {}
  try {
    data = event.data ? event.data.json() : {}
  } catch {
    // A payload that is not JSON still shows a generic notice.
  }
  const title = data.title || 'Punto Vecinal'
  event.waitUntil(self.registration.showNotification(title, {
    body: data.body || '',
    // The same tag replaces the previous notification, so grouped comments show one.
    tag: data.tag,
    icon: '/favicon.ico',
    data: { url: data.url || '/' }
  }))
})

self.addEventListener('notificationclick', (event) => {
  event.notification.close()
  const url = new URL(event.notification.data?.url || '/', self.location.origin).href
  event.waitUntil((async () => {
    const windows = await self.clients.matchAll({ type: 'window', includeUncontrolled: true })
    for (const client of windows) {
      if (new URL(client.url).origin === self.location.origin && 'focus' in client) {
        await client.focus()
        if ('navigate' in client) await client.navigate(url)
        return
      }
    }
    await self.clients.openWindow(url)
  })())
})
