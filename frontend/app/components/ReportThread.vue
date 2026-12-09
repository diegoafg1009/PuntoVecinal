<script setup lang="ts">
import { useInfiniteQuery } from '@tanstack/vue-query'
import { listReportThread } from '~/api'
import { listReportThreadQueryKey } from '~/api/@tanstack/vue-query.gen'
import type { ThreadPage } from '~/api/types.gen'

// One list with the aportes and the comments of the report, oldest first.
const props = defineProps<{ reportId: string, count: number }>()

const PAGE_SIZE = 20

const query = useInfiniteQuery(computed(() => ({
  queryKey: listReportThreadQueryKey({ path: { id: props.reportId } }),
  queryFn: async ({ pageParam, signal }: { pageParam: string | undefined, signal: AbortSignal }) => {
    const { data } = await listReportThread({
      path: { id: props.reportId },
      query: { limit: PAGE_SIZE, ...(pageParam && { cursor: pageParam }) },
      signal
    })
    if (!data) throw new Error('Could not load the thread')
    return data as ThreadPage
  },
  initialPageParam: undefined as string | undefined,
  getNextPageParam: (last: ThreadPage) => last.nextCursor ?? undefined,
  // Same bounds as the report: cached data must not outlive the signed photo links.
  staleTime: 5 * 60_000,
  gcTime: 30 * 60_000
})))

const items = computed(() => query.data.value?.pages.flatMap(page => page.items) ?? [])

const failedPhotos = ref(new Set<string>())
function markFailed(id: string) {
  failedPhotos.value = new Set(failedPhotos.value).add(id)
}
</script>

<template>
  <section class="space-y-3">
    <h2 class="text-sm font-semibold text-highlighted">
      Aportes y comentarios · {{ count }}
    </h2>

    <div v-if="query.isPending.value" class="space-y-3" aria-busy="true">
      <USkeleton class="h-10 w-full" />
      <USkeleton class="h-10 w-full" />
    </div>

    <div v-else-if="query.isError.value" class="space-y-2 text-center">
      <p class="text-sm text-muted">
        No pudimos cargar los aportes y comentarios.
      </p>
      <UButton label="Reintentar" color="neutral" variant="outline" size="sm" @click="query.refetch()" />
    </div>

    <p v-else-if="!items.length" class="text-sm text-muted">
      Todavía no hay aportes ni comentarios.
    </p>

    <ul v-else class="space-y-3">
      <li v-for="item in items" :key="`${item.kind}-${item.id}`" class="flex gap-2.5">
        <UAvatar icon="i-lucide-user" size="sm" class="shrink-0" />
        <div class="min-w-0 flex-1 space-y-0.5">
          <p class="flex flex-wrap items-center gap-1.5 text-xs font-medium text-muted">
            <span>{{ item.authorName ?? 'Vecino anónimo' }} · {{ publishedAgo(item.createdAt) }}</span>
            <UBadge v-if="item.kind === 'aporte'" label="Aporte" color="neutral" variant="soft" size="sm" />
          </p>
          <p class="text-sm break-words whitespace-pre-line">
            {{ item.text }}
          </p>
          <template v-if="item.photoUrl">
            <img
              v-if="!failedPhotos.has(item.id)"
              :src="item.photoUrl"
              alt="Foto del aporte"
              loading="lazy"
              class="mt-1.5 max-h-60 rounded-lg object-cover"
              @error="markFailed(item.id)"
            >
            <div v-else class="mt-1.5 flex size-24 items-center justify-center rounded-lg bg-accented text-muted">
              <UIcon name="i-lucide-camera" class="size-5" />
            </div>
          </template>
        </div>
      </li>
    </ul>

    <UButton
      v-if="query.hasNextPage.value"
      label="Ver más"
      color="neutral"
      variant="outline"
      block
      :loading="query.isFetchingNextPage.value"
      @click="query.fetchNextPage()"
    />
  </section>
</template>
