<script setup lang="ts">
import type { FormError } from '@nuxt/ui'
import { useInfiniteQuery } from '@tanstack/vue-query'
import { listMyReportsInfiniteOptions } from '~/api/@tanstack/vue-query.gen'
import type { MyReportPage } from '~/api/types.gen'

const PAGE_SIZE = 20

definePageMeta({ ownTopBarOnMobile: true })

const session = useSessionStore()
const router = useRouter()
const route = useRoute()
const toast = useToast()

const leaving = ref(false)

const name = computed(() => session.isAccount && session.accountName ? session.accountName : 'Vecino anónimo')
const subtitle = computed(() => session.isAccount ? `${session.email} · cuenta guardada` : 'Sesión solo en este celular')

// «Nombre o apodo»: what this neighbor publishes or joins with from now on.
const nameForm = useTemplateRef('nameForm')
const nameState = reactive({ name: session.savedName })
const savingName = ref(false)
const nameError = ref('')
const nameChanged = computed(() => nameState.name !== session.savedName)

watch(() => session.savedName, value => nameState.name = value)
watch(() => nameState.name, () => nameForm.value?.clear('name'))

function validateName(): FormError[] {
  if (nameState.name.trim()) return []
  return [{ name: 'name', message: 'Escribe tu nombre o apodo.' }]
}

async function saveName() {
  if (savingName.value) return
  savingName.value = true
  nameError.value = ''
  try {
    await session.saveName(nameState.name)
    toast.add({ title: 'Nombre guardado', icon: 'i-lucide-circle-check', color: 'success' })
  } catch {
    nameError.value = 'No pudimos guardar tu nombre. Inténtalo de nuevo.'
  } finally {
    savingName.value = false
  }
}

// «Mis reportes»: newest first, a page at a time.
const reports = useInfiniteQuery(computed(() => ({
  ...listMyReportsInfiniteOptions({ query: { limit: PAGE_SIZE } }),
  initialPageParam: undefined as never,
  getNextPageParam: (lastPage: MyReportPage) => lastPage.nextCursor ?? undefined,
  enabled: session.isAuthenticated
})))
const myReports = computed(() => reports.data.value?.pages.flatMap(page => page.items) ?? [])
const reportsTotal = computed(() => reports.data.value?.pages[0]?.total ?? 0)

// «Guardar con correo» on a report page lands here at the card.
const saveCard = useTemplateRef('saveCard')
onMounted(async () => {
  if (route.hash !== '#guardar-cuenta' || !saveCard.value) return
  await nextTick()
  document.getElementById('guardar-cuenta')?.scrollIntoView({ block: 'start' })
  saveCard.value.focus()
})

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

      <UForm
        ref="nameForm"
        :state="nameState"
        :validate="validateName"
        :validate-on="[]"
        class="flex flex-col gap-2.5"
        @submit="saveName"
      >
        <UFormField name="name" label="Nombre o apodo" :ui="{ label: 'font-semibold text-highlighted' }">
          <UInput v-model="nameState.name" :maxlength="AUTHOR_NAME_MAX_LENGTH" autocomplete="nickname" class="w-full" />
        </UFormField>
        <UAlert
          v-if="nameError"
          color="error"
          variant="subtle"
          icon="i-lucide-triangle-alert"
          :title="nameError"
          role="alert"
        />
        <UButton
          v-if="nameChanged"
          type="submit"
          label="Guardar"
          :loading="savingName"
          :disabled="savingName"
          block
        />
      </UForm>

      <UButton v-if="session.isAnonymous" label="Iniciar sesión" to="/login" block />
      <SaveAccountCard v-if="session.isAnonymous" ref="saveCard" />

      <section class="flex flex-col gap-2" aria-labelledby="my-reports-heading">
        <h2 id="my-reports-heading" class="text-sm font-semibold text-highlighted">
          Mis reportes<template v-if="reports.isSuccess.value"> · {{ reportsTotal }}</template>
        </h2>

        <div v-if="reports.isPending.value" class="space-y-2" aria-busy="true">
          <USkeleton class="h-12 w-full" />
          <USkeleton class="h-12 w-full" />
        </div>

        <div v-else-if="reports.isError.value && !myReports.length" class="space-y-3 py-4 text-center">
          <p class="text-sm text-muted">
            No pudimos cargar tus reportes.
          </p>
          <UButton label="Reintentar" color="neutral" variant="outline" @click="reports.refetch()" />
        </div>

        <p v-else-if="!myReports.length" class="py-2 text-sm text-muted">
          Todavía no publicaste reportes.
        </p>

        <template v-else>
          <ul class="divide-y divide-default rounded-lg border border-default">
            <li v-for="report in myReports" :key="report.id">
              <NuxtLink :to="`/reports/${report.id}`" class="flex items-center gap-2 p-3 hover:bg-elevated">
                <span class="min-w-0 flex-1 truncate text-sm text-highlighted">{{ report.title }}</span>
                <UBadge :label="statusLabel(report.status)" :color="statusColor(report.status)" variant="soft" size="sm" />
                <UIcon name="i-lucide-chevron-right" class="size-4 shrink-0 text-muted" />
              </NuxtLink>
            </li>
          </ul>
          <div v-if="reports.isFetchNextPageError.value" class="flex items-center justify-between gap-2">
            <p class="text-sm text-muted">
              No pudimos cargar más reportes.
            </p>
            <UButton label="Reintentar" color="neutral" variant="outline" size="sm" @click="reports.fetchNextPage()" />
          </div>
          <UButton
            v-else-if="reports.hasNextPage.value"
            label="Ver más"
            color="neutral"
            variant="outline"
            :loading="reports.isFetchingNextPage.value"
            block
            @click="reports.fetchNextPage()"
          />
        </template>
      </section>

      <ProfileSettings v-if="session.isAccount" />

      <UButton
        v-if="session.isAccount"
        label="Cerrar sesión"
        variant="outline"
        :loading="leaving"
        :disabled="leaving"
        block
        @click="signOut"
      />
    </div>
  </div>
</template>
