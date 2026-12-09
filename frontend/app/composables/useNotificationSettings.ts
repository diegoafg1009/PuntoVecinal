import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { getNotificationSettings, updateNotificationSettings } from '~/api'
import { getNotificationSettingsQueryKey } from '~/api/@tanstack/vue-query.gen'
import type { NotificationSettings, NotificationSettingsUpdate } from '~/api/types.gen'

/** Settings key per session, so a new sign-in never reuses the previous neighbor's answer. */
export function useNotificationSettingsKey() {
  const session = useSessionStore()
  return computed(() => [...getNotificationSettingsQueryKey(), session.userId] as const)
}

/** The account's notification settings; guests have none (the API answers 403). */
export function useNotificationSettings() {
  const session = useSessionStore()
  const queryKey = useNotificationSettingsKey()
  const queryClient = useQueryClient()

  const query = useQuery(computed(() => ({
    queryKey: queryKey.value,
    queryFn: async ({ signal }: { signal: AbortSignal }) => {
      const { data } = await getNotificationSettings({ signal, throwOnError: true })
      return data
    },
    enabled: session.isAccount
  })))

  const mutation = useMutation({
    mutationFn: async (changes: NotificationSettingsUpdate) => {
      const { data } = await updateNotificationSettings({ body: changes, throwOnError: true })
      return data
    },
    onMutate: async (changes) => {
      await queryClient.cancelQueries({ queryKey: queryKey.value })
      const previous = queryClient.getQueryData<NotificationSettings>(queryKey.value)
      queryClient.setQueryData<NotificationSettings>(queryKey.value, old => old && { ...old, ...changes })
      return { previous }
    },
    onSuccess: data => queryClient.setQueryData(queryKey.value, data),
    onError: (_error, _changes, context) => {
      if (context?.previous) queryClient.setQueryData(queryKey.value, context.previous)
    }
  })

  return { query, settings: computed(() => query.data.value), update: mutation.mutateAsync, saving: mutation.isPending }
}
