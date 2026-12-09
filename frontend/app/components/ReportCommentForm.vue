<script setup lang="ts">
import type { FormError } from '@nuxt/ui'
import { useMutation, useQueryClient } from '@tanstack/vue-query'
import { createReportComment } from '~/api'
import { getReportQueryKey, listReportThreadQueryKey } from '~/api/@tanstack/vue-query.gen'

const COMMENT_MAX_LENGTH = 500
// The counter only shows when the limit is near, so it does not crowd the field.
const COUNTER_FROM = 100
const TOO_MANY_REQUESTS = 429

const props = defineProps<{ reportId: string }>()

class CommentError extends Error {
  constructor(readonly status: number) {
    super(`Commenting failed with status ${status}`)
  }
}

const queryClient = useQueryClient()
const form = useTemplateRef('form')

const text = ref('')
const showName = ref(false)
const name = ref('')
const anonymous = ref(false)
const errorMessage = ref('')

const state = reactive({
  get text() { return text.value },
  get authorName() { return name.value }
})

// Never negative, even if the text got past the field's maxlength (e.g. set from code).
const remaining = computed(() => Math.max(0, COMMENT_MAX_LENGTH - text.value.length))
const canSend = computed(() => text.value.trim() !== '' && text.value.length <= COMMENT_MAX_LENGTH)

watch(name, (value) => {
  if (value.trim()) form.value?.clear('authorName')
})
watch(showName, () => form.value?.clear('authorName'))

function validate(): FormError[] {
  if (showName.value && !name.value.trim()) {
    return [{ name: 'authorName', message: 'Escribe tu nombre o apodo, o apaga la opción.' }]
  }
  return []
}

const { mutate, isPending } = useMutation({
  mutationFn: async (body: { text: string, authorName?: string }) => {
    const { data, error, response } = await createReportComment({ path: { id: props.reportId }, body })
    if (error !== undefined || !data) throw new CommentError(response?.status ?? 0)
    return data
  },
  onSuccess: () => {
    text.value = ''
    queryClient.invalidateQueries({ queryKey: listReportThreadQueryKey({ path: { id: props.reportId } }) })
    // The count in the thread heading comes from the report.
    queryClient.invalidateQueries({ queryKey: getReportQueryKey({ path: { id: props.reportId } }) })
  },
  onError: (error) => {
    errorMessage.value = error instanceof CommentError && error.status === TOO_MANY_REQUESTS
      ? 'Escribiste muchos comentarios seguidos. Espera unos minutos.'
      : 'No pudimos enviar tu comentario. Inténtalo de nuevo.'
  }
})

function submit() {
  if (isPending.value || !canSend.value) return
  errorMessage.value = ''
  const authorName = showName.value ? name.value.trim().slice(0, AUTHOR_NAME_MAX_LENGTH) : ''
  mutate({ text: text.value.trim(), ...(authorName && { authorName }) })
}
</script>

<template>
  <UForm
    ref="form"
    :state="state"
    :validate="validate"
    :validate-on="[]"
    class="flex flex-col gap-3"
    @submit="submit"
  >
    <div class="flex items-end gap-2">
      <UTextarea
        v-model="text"
        :maxlength="COMMENT_MAX_LENGTH"
        :rows="1"
        :maxrows="5"
        autoresize
        placeholder="Escribe un comentario…"
        aria-label="Escribe un comentario"
        class="min-w-0 flex-1"
      />
      <UButton
        type="submit"
        icon="i-lucide-send"
        aria-label="Enviar comentario"
        :loading="isPending"
        :disabled="isPending || !canSend"
      />
    </div>
    <p v-if="remaining <= COUNTER_FROM" class="-mt-1.5 text-xs text-muted" aria-live="polite">
      {{ remaining === 1 ? 'Queda 1 carácter' : `Quedan ${remaining} caracteres` }}
    </p>

    <ReportAuthorNameField v-model:show-name="showName" v-model:name="name" v-model:anonymous="anonymous" context="comment" />

    <UAlert
      v-if="errorMessage"
      color="error"
      variant="subtle"
      icon="i-lucide-triangle-alert"
      :title="errorMessage"
      role="alert"
    />
  </UForm>
</template>
