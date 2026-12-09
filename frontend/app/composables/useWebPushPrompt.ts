import { useQueryClient } from '@tanstack/vue-query'
import { getNotificationSettings } from '~/api'
import type { NotificationSettings } from '~/api/types.gen'

/**
 * The first-follow dialog. `offer()` is called after a neighbor follows something (publish, join,
 * aporte, support); it opens the dialog once per account, and only where push can work.
 */
export function useWebPushPrompt() {
  const open = useState('web-push-prompt-open', () => false)
  const session = useSessionStore()
  const queryClient = useQueryClient()
  const queryKey = useNotificationSettingsKey()

  async function offer() {
    if (!session.isAccount || !import.meta.client) return
    if (!('serviceWorker' in navigator && 'PushManager' in window && 'Notification' in window)) return
    if (Notification.permission === 'denied') return
    try {
      const settings = await queryClient.fetchQuery<NotificationSettings>({
        queryKey: queryKey.value,
        queryFn: async ({ signal }) => {
          const { data } = await getNotificationSettings({ signal, throwOnError: true })
          return data
        },
        staleTime: 60_000
      })
      if (settings.webPushKey && !settings.webPushAsked && !settings.webPushEnabled) open.value = true
    } catch {
      // Settings unavailable: the dialog is simply not shown.
    }
  }

  return { open, offer }
}
