export default defineNuxtRouteMiddleware(async (to) => {
  const session = useSessionStore()
  await session.initialize()

  // The callback screen decides for itself, whatever the session.
  if (to.path === '/auth/callback') return

  // The link in an email works without a session.
  if (to.path === '/unsubscribe') return

  if (!session.isAuthenticated && to.path !== '/welcome' && to.path !== '/login') {
    return navigateTo('/welcome')
  }
  if (session.isAccount && (to.path === '/welcome' || to.path === '/login')) {
    return navigateTo('/')
  }
  if (session.isAnonymous && to.path === '/welcome') {
    return navigateTo('/')
  }
})
