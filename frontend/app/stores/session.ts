import { isAuthApiError, type Session } from '@supabase/supabase-js'
import { claimGuestTransfer, createGuestTransfer } from '~/api'

const GUEST_TRANSFER_KEY = 'pv.guestTransfer'
/** A slow API must not hold the sign-in or the app start for longer than this. */
const TRANSFER_TIMEOUT_MS = 10_000

/**
 * Which sign-in may claim the ticket, so another neighbor signing in later on
 * the same device does not take the guest's activity: the email the link was
 * sent to, or the Google attempt started from this tab. Once an account
 * claims it, `owner` keeps the retries for that account only.
 */
interface TicketBinding {
  email?: string
  google?: boolean
  owner?: string
}

interface GuestTransferTicket extends TicketBinding {
  ticket: string
  expiresAt: string
}

/** `none`: there was nothing to move; `failed`: the ticket is kept to try again. */
export type TransferResult = 'none' | 'moved' | 'failed'

/** The email already belongs to an account, so it cannot be linked to a guest session. */
export class EmailInUseError extends Error {
  constructor() {
    super('The email already has an account')
  }
}

/** The stored ticket, dropping it if it is malformed or known to have expired. */
function readTicket(): GuestTransferTicket | null {
  try {
    const raw = localStorage.getItem(GUEST_TRANSFER_KEY)
    if (!raw) return null
    const data = JSON.parse(raw) as Partial<GuestTransferTicket> | null
    if (typeof data?.ticket === 'string' && typeof data.expiresAt === 'string' && Date.parse(data.expiresAt) > Date.now()) {
      return {
        ticket: data.ticket,
        expiresAt: data.expiresAt,
        ...(typeof data.email === 'string' && { email: data.email }),
        ...(data.google === true && { google: true }),
        ...(typeof data.owner === 'string' && { owner: data.owner })
      }
    }
    removeTicket()
  } catch {
    // Blocked storage or a broken value: there is no ticket to use.
  }
  return null
}

function writeTicket(ticket: GuestTransferTicket) {
  try {
    localStorage.setItem(GUEST_TRANSFER_KEY, JSON.stringify(ticket))
  } catch {
    // Blocked storage: nothing will be moved, the sign-in still works.
  }
}

function normalizeEmail(address: string): string {
  return address.trim().toLowerCase()
}

function removeTicket() {
  try {
    localStorage.removeItem(GUEST_TRANSFER_KEY)
  } catch {
    // Blocked storage: nothing was kept either.
  }
}

export const useSessionStore = defineStore('session', () => {
  const session = ref<Session | null>(null)

  const isAuthenticated = computed(() => session.value !== null)
  const userId = computed(() => session.value?.user.id ?? null)
  /** Whether the neighbor entered without an account. */
  const isAnonymous = computed(() => session.value?.user.is_anonymous ?? false)
  /** Whether the neighbor signed in to an account. */
  const isAccount = computed(() => isAuthenticated.value && !isAnonymous.value)
  const accessToken = computed(() => session.value?.access_token ?? null)
  const email = computed(() => session.value?.user.email ?? '')
  /** Name saved for this neighbor, guest or account; empty while there is none. */
  const savedName = computed(() => {
    const metadata = session.value?.user.user_metadata ?? {}
    // `display_name` is the one saved in the app; the others come from Google.
    const name = [metadata.display_name, metadata.full_name, metadata.name]
      .map(value => typeof value === 'string' ? value.trim() : '')
      .find(value => value !== '')
    return (name ?? '').slice(0, AUTHOR_NAME_MAX_LENGTH).trim()
  })
  /** Name the account publishes with; empty while it has none or for a guest. */
  const accountName = computed(() => isAccount.value ? savedName.value : '')

  let initialization: Promise<void> | undefined
  let transferClaim: Promise<TransferResult> | undefined

  /**
   * Restores the session stored on this device (supabase-js refreshes its
   * token on its own, and reads the one a sign-in link or Google brings in the
   * URL) and keeps the store in sync with later changes.
   */
  function initialize(): Promise<void> {
    initialization ??= (async () => {
      const supabase = useSupabase()
      const { data } = await supabase.auth.getSession()
      session.value = data.session
      supabase.auth.onAuthStateChange((_event, next) => {
        session.value = next
      })
      // A move left pending is retried before any screen loads data.
      await claimPendingTransfer()
    })()
    return initialization
  }

  /** Creates an anonymous session on this device, without asking for data. */
  async function signInAsGuest(): Promise<void> {
    const { data, error } = await useSupabase().auth.signInAnonymously()
    if (error) throw error
    session.value = data.session
  }

  /**
   * Before leaving a guest session to sign in, keeps a ticket that lets the
   * account claim what the guest did, bound to this sign-in. A failure does not
   * block the sign-in.
   */
  async function prepareGuestTransfer(binding: { email: string } | { google: true }): Promise<void> {
    // A ticket of an earlier, unfinished sign-in must not be claimed by this one.
    removeTicket()
    if (!isAnonymous.value) return
    try {
      const { data } = await createGuestTransfer({ signal: AbortSignal.timeout(TRANSFER_TIMEOUT_MS) })
      if (data) {
        writeTicket({
          ticket: data.ticket,
          expiresAt: data.expiresAt,
          ...('email' in binding ? { email: normalizeEmail(binding.email) } : { google: true })
        })
      }
    } catch {
      // Better to let the neighbor in than to block them: nothing will be moved.
    }
  }

  async function claim(ticket: string): Promise<TransferResult> {
    try {
      const { response } = await claimGuestTransfer({ body: { ticket }, signal: AbortSignal.timeout(TRANSFER_TIMEOUT_MS) })
      // 404: the ticket was already used or expired, so there is nothing left to try.
      if (response?.ok || response?.status === 404) {
        removeTicket()
        return response.ok ? 'moved' : 'none'
      }
    } catch {
      // No connection: same as an error answer.
    }
    return 'failed'
  }

  /** Whether the signed-in account is the one the ticket was kept for. */
  function mayClaim(pending: GuestTransferTicket, fromGoogle: boolean): boolean {
    if (pending.owner) return pending.owner === userId.value
    if (pending.email) return pending.email === normalizeEmail(email.value)
    // Google gives no email beforehand: only the return from the attempt started here counts.
    return pending.google === true && fromGoogle
  }

  /**
   * Moves the guest activity to the signed-in account, if a ticket kept for it
   * is waiting. `fromGoogle` is true only on the return from a Google attempt
   * started in this tab. It tries once per app load: later calls get the same result.
   */
  function claimPendingTransfer(options: { fromGoogle?: boolean } = {}): Promise<TransferResult> {
    if (transferClaim) return transferClaim
    const pending = isAccount.value ? readTicket() : null
    if (!pending) return Promise.resolve('none')
    if (!mayClaim(pending, options.fromGoogle === true)) {
      // Kept for another account: it can never be claimed by this one.
      if (pending.owner) removeTicket()
      return Promise.resolve('none')
    }
    // Retries after a failure stay with this account.
    if (!pending.owner && userId.value) writeTicket({ ...pending, owner: userId.value })
    transferClaim = claim(pending.ticket)
    return transferClaim
  }

  /** Where the link and Google send the neighbor back to. */
  function callbackUrl(): string {
    return `${window.location.origin}/auth/callback`
  }

  /** Emails a sign-in link; an email without an account gets one when it is opened. */
  async function requestEmailLink(address: string): Promise<void> {
    await prepareGuestTransfer({ email: address })
    forgetGoogleAttempt()
    const { error } = await useSupabase().auth.signInWithOtp({
      email: address,
      options: { emailRedirectTo: callbackUrl(), shouldCreateUser: true }
    })
    if (error) throw error
  }

  /**
   * Asks to turn this guest session into an account with `address`: the confirmation link keeps the
   * same user, so nothing moves. An email that already has an account throws `EmailInUseError`.
   */
  async function linkEmail(address: string): Promise<void> {
    // A ticket of an unfinished sign-in must not be claimed when this link comes back.
    removeTicket()
    const { error } = await useSupabase().auth.updateUser({ email: address }, { emailRedirectTo: callbackUrl() })
    if (error) throw isAuthApiError(error) && error.code === 'email_exists' ? new EmailInUseError() : error
  }

  /** Leaves the app towards Google, which comes back to the callback screen. */
  async function signInWithGoogle(): Promise<void> {
    await prepareGuestTransfer({ google: true })
    rememberGoogleAttempt()
    const { error } = await useSupabase().auth.signInWithOAuth({
      provider: 'google',
      options: { redirectTo: callbackUrl() }
    })
    if (error) throw error
  }

  /** Saves the name this neighbor publishes with; works for a guest too. */
  async function saveName(name: string): Promise<void> {
    const supabase = useSupabase()
    const { error } = await supabase.auth.updateUser({ data: { display_name: name.trim() } })
    if (error) throw error
    const { data } = await supabase.auth.getSession()
    session.value = data.session
  }

  /** Ends the session on this device, forgets what was kept for it and shows the welcome screen. */
  async function signOut(): Promise<void> {
    const { $queryClient } = useNuxtApp()
    const draft = useReportDraftStore()
    // supabase-js drops the local session even when the server cannot be reached.
    await useSupabase().auth.signOut({ scope: 'local' })
    session.value = null
    transferClaim = undefined
    removeTicket()
    draft.reset()
    await navigateTo('/welcome')
    // Cleared once the screens of the old session are gone, so none of them asks again.
    $queryClient.clear()
  }

  return {
    session, isAuthenticated, isAnonymous, isAccount, userId, accessToken, email, savedName, accountName,
    initialize, signInAsGuest, prepareGuestTransfer, claimPendingTransfer,
    requestEmailLink, linkEmail, signInWithGoogle, saveName, signOut
  }
})
