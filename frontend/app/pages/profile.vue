<script setup lang="ts">
definePageMeta({ ownTopBarOnMobile: true })

const session = useSessionStore()
const router = useRouter()

const leaving = ref(false)

const name = computed(() => session.isAccount && session.accountName ? session.accountName : 'Vecino anónimo')
const subtitle = computed(() => session.isAccount ? `${session.email} · cuenta guardada` : 'Sesión solo en este celular')

async function signOut() {
  leaving.value = true
  try {
    await session.signOut()
  } finally {
    leaving.value = false
  }
}

function goBack() {
  if (window.history.state?.back) router.back()
  else navigateTo('/')
}
</script>

<template>
  <div class="mx-auto w-full max-w-[560px] bg-default lg:rounded-xl lg:border lg:border-default">
    <div class="sticky top-0 z-10 flex h-14 items-center gap-1 border-b border-default bg-default pr-4 pl-2 lg:static lg:rounded-t-xl">
      <UButton icon="i-lucide-arrow-left" color="neutral" variant="ghost" aria-label="Volver" @click="goBack" />
      <h1 class="flex-1 px-1 font-semibold text-highlighted">
        Perfil
      </h1>
    </div>

    <div class="flex flex-col gap-3.5 p-4">
      <div class="flex items-center gap-3">
        <UAvatar icon="i-lucide-user" size="lg" />
        <div class="flex min-w-0 flex-1 flex-col gap-0.5">
          <p class="truncate font-semibold text-highlighted">
            {{ name }}
          </p>
          <p class="text-xs break-words text-muted">
            {{ subtitle }}
          </p>
        </div>
      </div>

      <UButton
        v-if="session.isAccount"
        label="Cerrar sesión"
        variant="outline"
        :loading="leaving"
        :disabled="leaving"
        block
        @click="signOut"
      />
      <UButton v-else label="Iniciar sesión" to="/login" block />
    </div>
  </div>
</template>
