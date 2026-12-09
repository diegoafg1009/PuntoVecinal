<script setup lang="ts">
// Who the neighbor appears as. Without an account: the «Mostrar mi nombre o apodo» switch and
// its input. With one: the account name and a switch to stay anonymous. Must live inside a UForm.
const props = defineProps<{ context: 'report' | 'join' | 'comment' }>()

const showName = defineModel<boolean>('showName', { required: true })
const name = defineModel<string>('name', { required: true })
/** With an account: stay anonymous. The parent keeps it when the choice must outlive this screen. */
const anonymous = defineModel<boolean>('anonymous', { default: false })

const ACCOUNT_LABELS = {
  report: {
    heading: '¿Cómo quieres publicarlo?',
    anonymous: 'Reportar como anónimo',
    helper: 'Se publica con los datos de tu cuenta.',
    hidden: 'Tu nombre no se mostrará en el reporte.'
  },
  join: {
    heading: '',
    anonymous: 'Sumarme como anónimo',
    helper: 'Te sumas con los datos de tu cuenta.',
    hidden: 'Tu nombre no se mostrará en este reporte.'
  },
  comment: {
    heading: '',
    anonymous: 'Comentar como anónimo',
    helper: 'Comentas con los datos de tu cuenta.',
    hidden: 'Tu nombre no se mostrará en este comentario.'
  }
}

const session = useSessionStore()

const canChooseName = computed(() => session.session?.user.is_anonymous === true)
const labels = computed(() => ACCOUNT_LABELS[props.context])

// With an account the parent's values follow the switch, replacing any name typed earlier as a guest.
watch([() => session.isAccount, () => session.accountName, anonymous], ([isAccount, accountName, hide]) => {
  if (!isAccount) return
  showName.value = !hide && accountName !== ''
  name.value = accountName
}, { immediate: true })

// A guest who saved a name in Perfil gets it when turning the switch on; a name typed already stays.
watch(showName, (on) => {
  if (on && canChooseName.value && !name.value.trim()) name.value = session.savedName
})
</script>

<template>
  <div v-if="session.isAccount" class="flex flex-col gap-3.5">
    <h2 v-if="labels.heading" class="text-sm font-semibold text-highlighted">
      {{ labels.heading }}
    </h2>
    <div class="flex items-center gap-2.5">
      <UAvatar icon="i-lucide-user" size="sm" />
      <div class="flex min-w-0 flex-col gap-0.5">
        <p class="truncate text-sm font-medium text-highlighted">
          {{ session.accountName || 'Vecino anónimo' }}
        </p>
        <p class="text-xs text-muted">
          {{ labels.helper }}
        </p>
      </div>
    </div>
    <USwitch
      v-model="anonymous"
      :label="labels.anonymous"
      :description="anonymous ? labels.hidden : undefined"
      unchecked-icon="i-lucide-x"
      checked-icon="i-lucide-check"
      :ui="{ root: 'flex-row-reverse items-center', wrapper: 'ms-0 me-3 flex-1', description: 'text-xs' }"
    />
  </div>

  <div v-else-if="canChooseName" class="flex flex-col gap-2">
    <USwitch v-model="showName" label="Mostrar mi nombre o apodo" />
    <UFormField v-if="showName" name="authorName" label="Nombre o apodo" :ui="{ label: 'font-semibold text-highlighted' }">
      <UInput v-model="name" :maxlength="AUTHOR_NAME_MAX_LENGTH" class="w-full" />
    </UFormField>
  </div>
</template>
