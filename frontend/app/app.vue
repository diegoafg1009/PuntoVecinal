<template>
  <UApp>
    <NuxtLayout>
      <NuxtPage />
    </NuxtLayout>
    <WebPushPrompt v-if="session.isAccount" />
  </UApp>
</template>

<script setup lang="ts">
const session = useSessionStore()
</script>
