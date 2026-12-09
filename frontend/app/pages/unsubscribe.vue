<script setup lang="ts">
// Public: the link in an email carries a signed token, so no session is needed.
import { unsubscribeEmail } from '~/api'

definePageMeta({ layout: 'blank' })

const route = useRoute()
const state = ref<'working' | 'done' | 'invalid' | 'error'>('working')

async function run() {
  state.value = 'working'
  const token = typeof route.query.token === 'string' ? route.query.token : ''
  if (!token) {
    state.value = 'invalid'
    return
  }
  try {
    const { response } = await unsubscribeEmail({ query: { token } })
    if (response?.ok) state.value = 'done'
    else state.value = response?.status === 400 ? 'invalid' : 'error'
  } catch {
    state.value = 'error'
  }
}

onMounted(run)
</script>

<template>
  <div class="flex min-h-screen items-center justify-center p-4 md:bg-elevated">
    <div class="flex w-full max-w-[560px] flex-col items-center gap-2.5 p-4 text-center md:rounded-xl md:border md:border-default md:bg-default">
      <UIcon name="i-lucide-map-pin" class="size-12 text-primary" />
      <h1 class="text-2xl font-medium text-highlighted">
        Punto Vecinal
      </h1>

      <div v-if="state === 'working'" aria-busy="true">
        <USkeleton class="h-4 w-56" />
      </div>
      <template v-else-if="state === 'done'">
        <p class="text-sm text-highlighted">
          Ya no te enviaremos avisos por correo. Puedes volver a activarlos en Perfil.
        </p>
        <UButton label="Ir a Punto Vecinal" to="/" />
      </template>
      <template v-else-if="state === 'invalid'">
        <p class="text-sm text-highlighted">
          Este enlace no funciona.
        </p>
        <UButton label="Ir a Punto Vecinal" to="/" />
      </template>
      <template v-else>
        <p class="text-sm text-highlighted">
          No pudimos completar el cambio. Inténtalo de nuevo.
        </p>
        <UButton label="Reintentar" color="neutral" variant="outline" @click="run" />
      </template>
    </div>
  </div>
</template>
