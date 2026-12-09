/** Registers the service worker that shows push notifications, where the browser supports them. */
export default defineNuxtPlugin(() => {
  if (!('serviceWorker' in navigator) || !('PushManager' in window)) return
  navigator.serviceWorker.register('/sw.js').catch(() => {
    // Without the worker, web notifications are simply unavailable.
  })
})
