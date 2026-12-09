<script setup lang="ts">
import { useInfiniteQuery, useMutation, useQueryClient } from '@tanstack/vue-query'
import { useIntersectionObserver } from '@vueuse/core'
import { markNoticeRead, setZone } from '~/api'
import { listNoticesInfiniteOptions } from '~/api/@tanstack/vue-query.gen'
import type { Notice, NoticePage } from '~/api/types.gen'

const PAGE_SIZE = 20
const DAY = 24 * 60 * 60_000

const session = useSessionStore()
const queryClient = useQueryClient()
const { settings, query: settingsQuery } = useNotificationSettings()

const query = useInfiniteQuery(computed(() => ({
  ...listNoticesInfiniteOptions({ query: { limit: PAGE_SIZE } }),
  initialPageParam: undefined as never,
  getNextPageParam: (lastPage: NoticePage) => lastPage.nextCursor ?? undefined,
  refetchOnWindowFocus: true,
  enabled: session.isAccount
})))

const notices = computed(() => query.data.value?.pages.flatMap(page => page.items) ?? [])

const sentinel = useTemplateRef('sentinel')
useIntersectionObserver(sentinel, ([entry]) => {
  if (entry?.isIntersecting && query.hasNextPage.value && !query.isFetchingNextPage.value && !query.isFetchNextPageError.value) {
    query.fetchNextPage()
  }
}, { rootMargin: '200px' })

// «Hoy» / «Esta semana» / «Antes», by the date the notice last changed; the list arrives newest first.
function groupOf(notice: Notice, now: Date): string {
  const updated = new Date(notice.updatedAt)
  const startOfToday = new Date(now.getFullYear(), now.getMonth(), now.getDate()).getTime()
  if (updated.getTime() >= startOfToday) return 'Hoy'
  if (updated.getTime() >= startOfToday - 6 * DAY) return 'Esta semana'
  return 'Antes'
}

const groups = computed(() => {
  const now = new Date()
  const result: { label: string, items: Notice[] }[] = []
  for (const notice of notices.value) {
    const label = groupOf(notice, now)
    const last = result[result.length - 1]
    if (last?.label === label) last.items.push(notice)
    else result.push({ label, items: [notice] })
  }
  return result
})

const KIND_ICONS: Record<Notice['kind'], string> = {
  aporte: 'i-lucide-image-plus',
  status: 'i-lucide-refresh-cw',
  comments: 'i-lucide-message-circle',
  support: 'i-lucide-users',
  nearby: 'i-lucide-map-pin'
}

function title(notice: Notice): string {
  switch (notice.kind) {
    case 'aporte':
      return notice.authorName ? `Nuevo aporte de ${notice.authorName}` : 'Nuevo aporte'
    case 'status':
      return notice.report.mine ? 'Tu reporte cambió de estado' : 'El reporte cambió de estado'
    case 'comments':
      return notice.count === 1 ? 'Nuevo comentario' : `${notice.count} comentarios nuevos`
    case 'support':
      return `Ahora a ${notice.count} vecinos les afecta`
    case 'nearby':
      return 'Nuevo reporte cerca de ti'
  }
}

function detail(notice: Notice): string {
  switch (notice.kind) {
    case 'status': {
      const label = notice.status === 'derivado' ? 'Derivado a la entidad' : notice.status ? statusLabel(notice.status) : ''
      return label ? `${notice.report.title} · ${label}` : notice.report.title
    }
    case 'nearby':
      return notice.distanceMeters === null
        ? notice.report.category
        : `${notice.report.category} · ${formatDistance(notice.distanceMeters)}`
    default:
      return notice.report.title
  }
}

// Marks the notice read right away, so the dot is gone when the neighbor comes back.
async function open(notice: Notice) {
  if (!notice.read) {
    try {
      await markNoticeRead({ path: { id: notice.id }, throwOnError: true })
    } catch {
      // The report page tries again with `?notice=`.
    }
    queryClient.invalidateQueries({ queryKey: [{ _id: 'listNotices' }] })
  }
  await navigateTo(`/reports/${notice.report.id}`)
}

// «Mi zona» is set on its own when the browser already allows the location and no zone is saved yet.
const queryKeyOfSettings = useNotificationSettingsKey()
const autoZone = useMutation({
  mutationFn: async (position: { latitude: number, longitude: number }) => {
    await setZone({ body: position, throwOnError: true })
    return position
  },
  onSuccess: position => queryClient.setQueryData(queryKeyOfSettings.value, (old: typeof settings.value) => old && {
    ...old,
    zone: position
  })
})

let zoneTried = false
watch(() => settingsQuery.isSuccess.value, async (ready) => {
  if (!ready || zoneTried || settings.value?.zone || !import.meta.client) return
  zoneTried = true
  try {
    const status = await navigator.permissions.query({ name: 'geolocation' })
    if (status.state !== 'granted') return
    const position = await new Promise<GeolocationPosition>((resolve, reject) =>
      navigator.geolocation.getCurrentPosition(resolve, reject, { timeout: 10_000, maximumAge: 60_000 }))
    autoZone.mutate({ latitude: position.coords.latitude, longitude: position.coords.longitude })
  } catch {
    // Without the location the neighbor can set the zone in Perfil.
  }
}, { immediate: true })
</script>

<template>
  <div v-if="session.isAnonymous" class="mx-auto flex w-full max-w-[560px] flex-col items-center gap-2.5 px-4 py-20 text-center">
    <UIcon name="i-lucide-bell" class="size-10 text-primary" />
    <p class="text-sm font-medium text-highlighted">
      Los avisos necesitan una cuenta
    </p>
    <p class="text-xs text-muted">
      Guarda tu cuenta con tu correo para recibir novedades de los reportes que sigues. No pierdes lo que publicaste.
    </p>
    <div class="mt-1.5 flex flex-col items-center gap-1">
      <UButton label="Guardar mi cuenta" to="/profile#guardar-cuenta" />
      <UButton label="Ya tengo cuenta" to="/login" color="neutral" variant="link" />
    </div>
  </div>

  <div v-else class="mx-auto w-full max-w-[560px] bg-default lg:rounded-xl lg:border lg:border-default">
    <h1 class="hidden border-b border-default px-4 py-3 font-semibold text-highlighted lg:block">
      Avisos
    </h1>

    <div class="flex flex-col gap-2.5 p-4">
      <div v-if="query.isPending.value" class="space-y-2.5" aria-busy="true">
        <USkeleton v-for="n in 4" :key="n" class="h-16 w-full" />
      </div>

      <div v-else-if="query.isError.value && !notices.length" class="space-y-3 py-10 text-center">
        <p class="text-muted">
          No pudimos cargar tus avisos.
        </p>
        <UButton label="Reintentar" color="neutral" variant="outline" @click="query.refetch()" />
      </div>

      <div v-else-if="!notices.length" class="flex flex-col items-center gap-2 py-16 text-center">
        <UIcon name="i-lucide-bell" class="size-10 text-primary" />
        <p class="text-sm font-medium text-highlighted">
          Aún no tienes avisos
        </p>
        <p class="text-xs text-muted">
          Cuando un reporte que sigues tenga novedades, las verás aquí.
        </p>
      </div>

      <template v-else>
        <template v-for="group in groups" :key="group.label">
          <p class="text-xs font-medium text-muted">
            {{ group.label }}
          </p>
          <button
            v-for="notice in group.items"
            :key="notice.id"
            type="button"
            class="flex w-full cursor-pointer items-start gap-3 rounded-lg border border-default p-3 text-left"
            :class="notice.read ? 'bg-default' : 'bg-elevated'"
            @click="open(notice)"
          >
            <span
              class="flex size-9 shrink-0 items-center justify-center rounded-full"
              :class="notice.read ? 'bg-accented' : 'bg-primary/10'"
            >
              <UIcon :name="KIND_ICONS[notice.kind]" class="size-[18px]" :class="notice.read ? 'text-muted' : 'text-primary'" />
            </span>
            <span class="flex min-w-0 flex-1 flex-col gap-0.5 break-words">
              <span class="text-sm font-medium text-highlighted">{{ title(notice) }}</span>
              <span class="text-xs text-muted">{{ detail(notice) }}</span>
            </span>
            <span class="flex shrink-0 flex-col items-end gap-1.5">
              <span class="whitespace-nowrap text-xs text-dimmed">{{ publishedAgo(notice.updatedAt) }}</span>
              <span v-if="!notice.read" class="size-2 rounded-full bg-primary" aria-label="Sin leer" />
            </span>
          </button>
        </template>

        <div v-if="query.isFetchNextPageError.value" class="space-y-2 py-4 text-center">
          <p class="text-sm text-muted">
            No pudimos cargar más avisos.
          </p>
          <UButton label="Reintentar" color="neutral" variant="outline" size="sm" @click="query.fetchNextPage()" />
        </div>
        <template v-else>
          <div ref="sentinel" class="h-1" />
          <div v-if="query.isFetchingNextPage.value" class="flex justify-center py-4">
            <UIcon name="i-lucide-loader-circle" class="size-5 animate-spin text-muted" />
          </div>
          <UButton
            v-else-if="query.hasNextPage.value"
            label="Ver más"
            color="neutral"
            variant="outline"
            class="self-center"
            @click="query.fetchNextPage()"
          />
        </template>
      </template>
    </div>
  </div>
</template>
