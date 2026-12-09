<script setup lang="ts">
// «Ajustes» in Perfil, accounts only: the three notification switches and «Mi zona».
import { useMutation, useQueryClient } from '@tanstack/vue-query'
import { clearZone, setZone } from '~/api'

const toast = useToast()
const queryClient = useQueryClient()
const neighborLocation = useNeighborLocation()
const queryKey = useNotificationSettingsKey()
const { query, settings, update } = useNotificationSettings()
const webPush = useWebPush()

const SAVE_ERROR = 'No pudimos guardar el cambio. Inténtalo de nuevo.'

async function change(changes: Parameters<typeof update>[0]) {
  try {
    await update(changes)
  } catch {
    toast.add({ title: SAVE_ERROR, color: 'error' })
  }
}

const emailEnabled = computed({
  get: () => !!settings.value?.emailEnabled && !!settings.value?.hasEmail,
  set: value => change({ emailEnabled: value })
})
const nearbyEnabled = computed({
  get: () => !!settings.value?.nearbyEnabled,
  set: value => change({ nearbyEnabled: value })
})

const pushBlocked = computed(() => webPush.permission.value === 'denied')
const pushEnabled = computed({
  get: () => !!settings.value?.webPushEnabled && !pushBlocked.value,
  set: async (value) => {
    if (!value) {
      if (!(await webPush.unsubscribe())) toast.add({ title: SAVE_ERROR, color: 'error' })
      return
    }
    const result = await webPush.subscribe()
    if (result === 'denied') toast.add({ title: 'El navegador bloqueó los avisos. Permítelos desde sus ajustes.', color: 'error' })
    else if (result === 'failed') toast.add({ title: SAVE_ERROR, color: 'error' })
  }
})

// «Mi zona»: the saved point, edited on the map and saved with «Guardar».
const draftZone = ref<DraftLocation | null>(null)
watch(() => settings.value?.zone, (zone) => {
  draftZone.value = zone ? { lat: zone.latitude, lng: zone.longitude } : null
}, { immediate: true })

const zoneChanged = computed(() => {
  const saved = settings.value?.zone
  if (!draftZone.value) return false
  return !saved || saved.latitude !== draftZone.value.lat || saved.longitude !== draftZone.value.lng
})

const zoneMutation = useMutation({
  mutationFn: async (zone: DraftLocation | null) => {
    if (zone) await setZone({ body: { latitude: zone.lat, longitude: zone.lng }, throwOnError: true })
    else await clearZone({ throwOnError: true })
  },
  onSuccess: (_data, zone) => {
    queryClient.setQueryData(queryKey.value, (old: typeof settings.value) => old && {
      ...old,
      zone: zone ? { latitude: zone.lat, longitude: zone.lng } : null
    })
    toast.add({ title: zone ? 'Zona guardada' : 'Zona quitada', icon: 'i-lucide-circle-check', color: 'success' })
  },
  onError: () => toast.add({ title: SAVE_ERROR, color: 'error' })
})

async function useCurrentLocation() {
  if (!(await neighborLocation.share('No pudimos obtener tu ubicación. Marca tu zona en el mapa.'))) return
  const here = neighborLocation.location.value
  if (here) draftZone.value = { lat: here.latitude, lng: here.longitude }
}

function removeZone() {
  zoneMutation.mutate(null)
}
</script>

<template>
  <section class="flex flex-col gap-3" aria-labelledby="settings-heading">
    <h2 id="settings-heading" class="text-sm font-semibold text-highlighted">
      Ajustes
    </h2>

    <div v-if="query.isPending.value" class="space-y-2" aria-busy="true">
      <USkeleton class="h-10 w-full" />
      <USkeleton class="h-10 w-full" />
    </div>

    <div v-else-if="!settings" class="space-y-3 py-2 text-center">
      <p class="text-sm text-muted">
        No pudimos cargar tus ajustes.
      </p>
      <UButton label="Reintentar" color="neutral" variant="outline" @click="query.refetch()" />
    </div>

    <template v-else>
      <USwitch
        v-model="emailEnabled"
        label="Avisos por correo"
        :description="settings.hasEmail ? 'Solo novedades importantes de lo que sigues' : 'Tu cuenta no tiene correo'"
        :disabled="!settings.hasEmail"
        class="w-full"
        :ui="{ root: 'flex-row-reverse justify-between', wrapper: 'ms-0' }"
      />
      <USwitch
        v-if="settings.webPushKey && webPush.supported.value"
        v-model="pushEnabled"
        label="Notificaciones web"
        :description="pushBlocked ? 'Bloqueadas en este navegador. Permítelas desde sus ajustes.' : 'En este navegador, si lo aceptas'"
        :disabled="pushBlocked"
        class="w-full"
        :ui="{ root: 'flex-row-reverse justify-between', wrapper: 'ms-0' }"
      />
      <USwitch
        v-model="nearbyEnabled"
        label="Reportes nuevos cerca"
        description="A unos 300 m de tu ubicación de referencia"
        class="w-full"
        :ui="{ root: 'flex-row-reverse justify-between', wrapper: 'ms-0' }"
      />

      <div class="flex flex-col gap-2">
        <p class="text-sm font-semibold text-highlighted">
          Mi zona
        </p>
        <p class="text-xs text-muted">
          Los reportes nuevos a unos 300 m de este punto te llegan como aviso.
        </p>
        <ReportLocationMap v-model:location="draftZone" />
        <div class="flex flex-wrap gap-2">
          <UButton
            label="Usar mi ubicación actual"
            icon="i-lucide-locate-fixed"
            color="neutral"
            variant="outline"
            size="sm"
            :loading="neighborLocation.locating.value"
            @click="useCurrentLocation"
          />
          <UButton
            v-if="zoneChanged"
            label="Guardar"
            size="sm"
            :loading="zoneMutation.isPending.value"
            @click="draftZone && zoneMutation.mutate(draftZone)"
          />
          <UButton
            v-if="settings.zone"
            label="Quitar"
            color="neutral"
            variant="ghost"
            size="sm"
            :disabled="zoneMutation.isPending.value"
            @click="removeZone"
          />
        </div>
      </div>
    </template>
  </section>
</template>
