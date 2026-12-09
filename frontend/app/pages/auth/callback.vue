<script setup lang="ts">
// Where the sign-in link and Google come back to. supabase-js reads the URL while the session
// is initialized; this screen only decides what the neighbor sees next.
import type { FormError } from '@nuxt/ui'
import { useQueryClient } from '@tanstack/vue-query'

definePageMeta({ layout: 'blank' })

const session = useSessionStore()
const route = useRoute()
const toast = useToast()
const queryClient = useQueryClient()

const step = ref<'finishing' | 'invalid' | 'name'>('finishing')

const form = useTemplateRef('form')
const state = reactive({ name: '' })
const saving = ref(false)
const saveError = ref('')

watch(() => state.name, () => form.value?.clear('name'))

/** Supabase reports a failed sign-in in the query, the hash or both. */
function cameBackWithError(): boolean {
  const hash = new URLSearchParams(route.hash.slice(1))
  return ['error', 'error_description'].some(key => key in route.query || hash.has(key))
}

function enterApp() {
  return navigateTo('/', { replace: true })
}

onMounted(async () => {
  const failed = cameBackWithError()
  const fromGoogle = takeGoogleAttempt()
  await session.initialize()

  if (failed || !session.isAccount) {
    if (fromGoogle) await navigateTo({ path: '/login', query: { error: 'google' } }, { replace: true })
    else step.value = 'invalid'
    return
  }

  const transfer = await session.claimPendingTransfer({ fromGoogle })
  if (transfer === 'moved') {
    // Authorship and support states changed.
    queryClient.invalidateQueries()
  } else if (transfer === 'failed') {
    toast.add({
      title: 'No pudimos pasar tus reportes de invitado',
      description: 'Lo intentaremos de nuevo cuando vuelvas a abrir la app.',
      icon: 'i-lucide-triangle-alert',
      color: 'warning'
    })
  }

  if (session.accountName) await enterApp()
  else step.value = 'name'
})

function validate(): FormError[] {
  if (state.name.trim()) return []
  return [{ name: 'name', message: 'Escribe tu nombre o apodo.' }]
}

async function saveName() {
  if (saving.value) return
  saving.value = true
  saveError.value = ''
  try {
    await session.saveAccountName(state.name)
    await enterApp()
  } catch {
    saveError.value = 'No pudimos guardar tu nombre. Inténtalo de nuevo.'
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <AuthScreen title="Iniciar sesión">
    <div v-if="step === 'finishing'" class="flex flex-col items-center gap-2.5 py-10" aria-busy="true">
      <UIcon name="i-lucide-loader-circle" class="size-8 animate-spin text-primary" />
      <p class="text-sm text-muted" role="status">
        Entrando a tu cuenta…
      </p>
    </div>

    <template v-else-if="step === 'invalid'">
      <div class="flex flex-col items-center gap-2.5 py-6 text-center" role="alert">
        <UIcon name="i-lucide-link-2-off" class="size-10 text-muted" />
        <h2 class="font-semibold text-highlighted">
          Este enlace ya no funciona
        </h2>
        <p class="text-sm text-muted">
          Puede que haya vencido o que ya lo hayas usado.
        </p>
      </div>
      <UButton label="Pedir otro enlace" to="/login" replace block />
    </template>

    <UForm
      v-else
      ref="form"
      :state="state"
      :validate="validate"
      :validate-on="[]"
      class="flex flex-col gap-2.5"
      @submit="saveName"
    >
      <UFormField name="name" label="¿Cómo quieres aparecer?">
        <UInput v-model="state.name" :maxlength="AUTHOR_NAME_MAX_LENGTH" autocomplete="nickname" class="w-full" />
      </UFormField>
      <UAlert
        v-if="saveError"
        color="error"
        variant="subtle"
        icon="i-lucide-triangle-alert"
        :title="saveError"
        role="alert"
      />
      <UButton type="submit" label="Guardar" :loading="saving" :disabled="saving" block />
    </UForm>
  </AuthScreen>
</template>
