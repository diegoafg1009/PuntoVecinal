<script setup lang="ts">
import { useMutation, useQueryClient } from '@tanstack/vue-query'
import { followReport, unfollowReport } from '~/api'
import { getReportQueryKey } from '~/api/@tanstack/vue-query.gen'
import type { Report } from '~/api/types.gen'

const props = defineProps<{ report: Report }>()

const toast = useToast()
const queryClient = useQueryClient()
const webPushPrompt = useWebPushPrompt()

const queryKey = computed(() => getReportQueryKey({ path: { id: props.report.id } }))

function patch(following: boolean) {
  queryClient.setQueryData<Report>(queryKey.value, old => old && { ...old, following })
}

const { mutate, isPending } = useMutation({
  mutationFn: async (on: boolean) => {
    const call = on ? followReport : unfollowReport
    const { error } = await call({ path: { id: props.report.id } })
    if (error !== undefined) throw new Error('Follow request failed')
  },
  onMutate: (on) => {
    const previous = props.report.following
    patch(on)
    return { previous }
  },
  onSuccess: (_data, on) => {
    toast.add({
      title: on ? 'Te avisaremos de sus novedades.' : 'Ya no recibirás avisos de este reporte.',
      color: 'success'
    })
    if (on) webPushPrompt.offer()
  },
  onError: (_error, on, context) => {
    patch(context?.previous ?? !on)
    toast.add({ title: 'No pudimos guardar el seguimiento. Inténtalo de nuevo.', color: 'error' })
  }
})

// A tap while a request is pending is ignored, so the final state is the API's.
function toggle() {
  if (isPending.value) return
  mutate(!props.report.following)
}
</script>

<template>
  <UButton
    :label="report.following ? 'Dejar de seguir' : 'Seguir'"
    :icon="report.following ? 'i-lucide-bell-off' : 'i-lucide-bell'"
    color="neutral"
    variant="outline"
    :aria-pressed="report.following"
    @click="toggle"
  />
</template>
