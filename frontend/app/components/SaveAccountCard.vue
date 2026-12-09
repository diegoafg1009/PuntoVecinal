<script setup lang="ts">
// «Guarda tu cuenta»: a guest asks for a link that turns their session into an account with an
// email, keeping what they published. Shown in Perfil to guests only.
import type { FormError } from '@nuxt/ui'
import { isAuthApiError } from '@supabase/supabase-js'
import { EmailInUseError } from '~/stores/session'

const TOO_MANY_REQUESTS = 429
const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/

const session = useSessionStore()

const form = useTemplateRef('form')
const input = useTemplateRef('input')
const state = reactive({ email: '' })
const sentTo = ref('')
const sending = ref(false)
const errorMessage = ref('')
const emailInUse = ref(false)

watch(() => state.email, () => {
  form.value?.clear('email')
  emailInUse.value = false
})

function validate(): FormError[] {
  if (EMAIL_PATTERN.test(state.email.trim())) return []
  return [{ name: 'email', message: 'Escribe un correo válido.' }]
}

async function send() {
  if (sending.value) return
  const email = state.email.trim()
  sending.value = true
  errorMessage.value = ''
  emailInUse.value = false
  try {
    await session.linkEmail(email)
    sentTo.value = email
  } catch (error) {
    if (error instanceof EmailInUseError) emailInUse.value = true
    else {
      errorMessage.value = isAuthApiError(error) && error.status === TOO_MANY_REQUESTS
        ? 'Pediste varios enlaces seguidos. Inténtalo de nuevo más tarde.'
        : 'No pudimos enviarte el enlace. Revisa tu conexión e inténtalo de nuevo más tarde.'
    }
  } finally {
    sending.value = false
  }
}

function useAnotherEmail() {
  sentTo.value = ''
  state.email = ''
}

defineExpose({ focus: () => input.value?.inputRef?.focus() })
</script>

<template>
  <UCard id="guardar-cuenta" class="scroll-mt-20">
    <div class="flex flex-col gap-2.5">
      <div class="flex flex-col gap-0.5">
        <h2 class="font-semibold text-highlighted">
          Guarda tu cuenta
        </h2>
        <p class="text-xs text-muted">
          Te enviamos un enlace mágico, sin contraseña. No pierdes lo publicado.
        </p>
      </div>

      <template v-if="sentTo">
        <p class="text-sm text-highlighted" role="status">
          Te enviamos un enlace a <strong class="break-all">{{ sentTo }}</strong>. Ábrelo para guardar tu cuenta.
        </p>
        <UButton label="Usar otro correo" color="neutral" variant="outline" block @click="useAnotherEmail" />
      </template>

      <template v-else>
        <UAlert
          v-if="emailInUse"
          color="warning"
          variant="subtle"
          icon="i-lucide-info"
          title="Ese correo ya tiene una cuenta."
          :actions="[{ label: 'Iniciar sesión', to: { path: '/login', query: { email: state.email.trim() } }, color: 'neutral', variant: 'outline' }]"
          role="alert"
        />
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
          @submit="send"
        >
          <UFormField name="email" label="Correo">
            <UInput
              ref="input"
              v-model="state.email"
              type="email"
              icon="i-lucide-mail"
              autocomplete="email"
              placeholder="tu@correo.com"
              class="w-full"
            />
          </UFormField>
          <UButton type="submit" label="Enviar enlace" :loading="sending" :disabled="sending" block />
        </UForm>
      </template>
    </div>
  </UCard>
</template>
