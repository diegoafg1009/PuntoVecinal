import { QueryClient, VueQueryPlugin } from '@tanstack/vue-query'

export default defineNuxtPlugin((nuxtApp) => {
  const queryClient = new QueryClient()
  nuxtApp.vueApp.use(VueQueryPlugin, { queryClient })
  // Also reachable outside a component, e.g. to empty the cache on sign out.
  return { provide: { queryClient } }
})
