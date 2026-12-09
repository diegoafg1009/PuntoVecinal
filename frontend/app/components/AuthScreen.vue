<script setup lang="ts">
// Frame of the sign-in screens (Figma 00b): no navigation; on desktop, the brand and a centered column.
defineProps<{ title: string }>()
</script>

<template>
  <div class="flex min-h-screen flex-col bg-default md:bg-elevated">
    <header class="hidden h-16 items-center gap-2 border-b border-default bg-default px-6 md:flex">
      <UIcon name="i-lucide-map-pin" class="size-[22px] text-primary" />
      <span class="font-semibold text-highlighted">Punto Vecinal</span>
    </header>

    <main class="flex flex-1 flex-col items-center md:pt-6 md:pb-10">
      <div class="w-full max-w-[560px] bg-default md:rounded-xl md:border md:border-default">
        <div class="flex h-14 items-center gap-1 border-b border-default pr-4 pl-2">
          <slot name="back" />
          <h1 class="flex-1 px-1 font-semibold text-highlighted">
            {{ title }}
          </h1>
        </div>
        <div class="flex flex-col gap-2.5 p-4">
          <slot />
        </div>
      </div>
    </main>
  </div>
</template>
