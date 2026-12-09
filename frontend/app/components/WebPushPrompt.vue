<script setup lang="ts">
const toast = useToast()
const { open } = useWebPushPrompt()
const { subscribe } = useWebPush()
const { update } = useNotificationSettings()

const working = ref(false)

async function activate() {
  working.value = true
  const result = await subscribe()
  working.value = false
  open.value = false
  if (result === 'subscribed') {
    toast.add({ title: 'Avisos del navegador activados', icon: 'i-lucide-circle-check', color: 'success' })
  } else if (result === 'denied') {
    toast.add({ title: 'El navegador bloqueó los avisos. Puedes permitirlos desde sus ajustes.', color: 'neutral' })
  } else {
    toast.add({ title: 'No pudimos activar los avisos. Inténtalo desde Perfil.', color: 'error' })
  }
}

async function dismiss() {
  open.value = false
  try {
    await update({ webPushAsked: true })
  } catch {
    // It may be shown again next time; nothing else to do.
  }
}
</script>

<template>
  <UModal
    :open="open"
    title="Entérate al instante"
    description="Te avisaremos cuando un reporte que sigues tenga un aporte, cambie de estado o reciba comentarios. Puedes cambiarlo en Perfil."
    @update:open="value => !value && dismiss()"
  >
    <template #footer>
      <div class="flex w-full justify-end gap-2">
        <UButton label="Ahora no" color="neutral" variant="outline" :disabled="working" @click="dismiss" />
        <UButton label="Activar" :loading="working" :disabled="working" @click="activate" />
      </div>
    </template>
  </UModal>
</template>
