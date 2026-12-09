import { addPushSubscription, removePushSubscription } from '~/api'

export type WebPushResult = 'subscribed' | 'denied' | 'failed'

/** Converts the public VAPID key (URL-safe base64) to what `pushManager.subscribe` expects. */
function keyToBytes(key: string): Uint8Array<ArrayBuffer> {
  const padded = key.replace(/-/g, '+').replace(/_/g, '/').padEnd(Math.ceil(key.length / 4) * 4, '=')
  const raw = atob(padded)
  const bytes = new Uint8Array(new ArrayBuffer(raw.length))
  for (let i = 0; i < raw.length; i++) bytes[i] = raw.charCodeAt(i)
  return bytes
}

/** Web push for this browser: turns it on and off and tells what the browser allows. */
export function useWebPush() {
  const { settings, update } = useNotificationSettings()

  const supported = computed(() => import.meta.client
    && 'serviceWorker' in navigator && 'PushManager' in window && 'Notification' in window)
  /** The server has push configured and this browser can receive it. */
  const available = computed(() => supported.value && !!settings.value?.webPushKey)

  const permission = ref<NotificationPermission>(import.meta.client && 'Notification' in window ? Notification.permission : 'default')

  async function registration() {
    return await navigator.serviceWorker.ready
  }

  async function subscribe(): Promise<WebPushResult> {
    const key = settings.value?.webPushKey
    if (!supported.value || !key) return 'failed'
    try {
      permission.value = await Notification.requestPermission()
      if (permission.value !== 'granted') {
        await update({ webPushAsked: true })
        return 'denied'
      }
      const reg = await registration()
      const existing = await reg.pushManager.getSubscription()
      const subscription = existing ?? await reg.pushManager.subscribe({
        userVisibleOnly: true,
        applicationServerKey: keyToBytes(key)
      })
      const json = subscription.toJSON()
      const p256dh = json.keys?.p256dh
      const auth = json.keys?.auth
      if (!json.endpoint || !p256dh || !auth) return 'failed'
      await addPushSubscription({ body: { endpoint: json.endpoint, keys: { p256dh, auth } }, throwOnError: true })
      await update({ webPushEnabled: true, webPushAsked: true })
      return 'subscribed'
    } catch {
      return 'failed'
    }
  }

  async function unsubscribe(): Promise<boolean> {
    try {
      if (supported.value) {
        const reg = await registration()
        const subscription = await reg.pushManager.getSubscription()
        if (subscription) {
          await removePushSubscription({ query: { endpoint: subscription.endpoint }, throwOnError: true })
          await subscription.unsubscribe()
        }
      }
      await update({ webPushEnabled: false })
      return true
    } catch {
      return false
    }
  }

  return { supported, available, permission, subscribe, unsubscribe }
}
