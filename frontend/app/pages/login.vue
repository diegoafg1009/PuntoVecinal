<script setup lang="ts">
import type { FormError } from '@nuxt/ui'
import { isAuthApiError } from '@supabase/supabase-js'

const TOO_MANY_REQUESTS = 429
const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/

definePageMeta({ layout: 'blank' })

const session = useSessionStore()
const route = useRoute()
const router = useRouter()

const form = useTemplateRef('form')
// «Iniciar sesión» from the save-account card brings the email the neighbor already wrote.
const state = reactive({ email: typeof route.query.email === 'string' ? route.query.email : '' })
const sentTo = ref('')
const sending = ref(false)
const leavingToGoogle = ref(false)
const GOOGLE_FAILED = 'No pudimos continuar con Google. Inténtalo de nuevo.'
// The callback screen sends the neighbor back here when Google is cancelled or fails.
const errorMessage = ref(route.query.error === 'google' ? GOOGLE_FAILED : '')

watch(() => state.email, () => form.value?.clear('email'))

// Coming back from Google with the browser's back button may restore this page as it was left.
function restore(event: PageTransitionEvent) {
  if (event.persisted) leavingToGoogle.value = false
}
onMounted(() => window.addEventListener('pageshow', restore))
onBeforeUnmount(() => window.removeEventListener('pageshow', restore))

function validate(): FormError[] {
  if (EMAIL_PATTERN.test(state.email.trim())) return []
  return [{ name: 'email', message: 'Escribe un correo válido.' }]
}

async function sendLink() {
  if (sending.value || leavingToGoogle.value) return
  const email = state.email.trim()
  sending.value = true
  errorMessage.value = ''
  try {
    await session.requestEmailLink(email)
    sentTo.value = email
  } catch (error) {
    errorMessage.value = isAuthApiError(error) && error.status === TOO_MANY_REQUESTS
      ? 'Pediste varios enlaces seguidos. Inténtalo de nuevo más tarde.'
      : 'No pudimos enviarte el enlace. Revisa tu conexión e inténtalo de nuevo más tarde.'
  } finally {
    sending.value = false
  }
}

async function continueWithGoogle() {
  leavingToGoogle.value = true
  errorMessage.value = ''
  try {
    // On success the browser leaves for Google, so the button keeps loading.
    await session.signInWithGoogle()
  } catch {
    errorMessage.value = GOOGLE_FAILED
    leavingToGoogle.value = false
  }
}

function goBack() {
  if (window.history.state?.back) router.back()
  else navigateTo('/welcome')
}
</script>

<template>
  <AuthScreen title="Iniciar sesión">
    <template #back>
      <UButton icon="i-lucide-arrow-left" color="neutral" variant="ghost" aria-label="Volver" @click="goBack" />
    </template>

    <template v-if="sentTo">
      <p class="text-sm text-highlighted" role="status">
        Te enviamos un enlace a <strong class="break-all">{{ sentTo }}</strong>. Ábrelo en este celular para entrar.
      </p>
      <UButton label="Usar otro correo" color="neutral" variant="outline" block @click="sentTo = ''" />
    </template>

    <template v-else>
      <UAlert
        v-if="errorMessage"
        color="error"
        variant="subtle"
        icon="i-lucide-triangle-alert"
        :title="errorMessage"
        role="alert"
      />

      <UForm
        ref="form"
        :state="state"
        :validate="validate"
        :validate-on="[]"
        novalidate
        class="flex flex-col gap-2.5"
        @submit="sendLink"
      >
        <UFormField name="email" label="Correo">
          <UInput
            v-model="state.email"
            type="email"
            autocomplete="email"
            placeholder="tu@correo.com"
            class="w-full"
          />
        </UFormField>
        <UButton type="submit" label="Enviarme un enlace" :loading="sending" :disabled="sending || leavingToGoogle" block />
      </UForm>

      <p class="text-center text-[11px] text-muted">
        o
      </p>

      <GoogleSignInButton
        :loading="leavingToGoogle"
        :disabled="sending || leavingToGoogle"
        @click="continueWithGoogle"
      />

      <p class="text-center text-[11px] text-muted">
        Sin contraseña: te llega un enlace al correo. Si ya publicaste como invitado en este dispositivo, esos reportes pasan a tu cuenta.
      </p>
    </template>
  </AuthScreen>
</template>
