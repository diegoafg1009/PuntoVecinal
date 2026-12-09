// Google and the email link come back to the same callback screen with similar errors.
// A mark kept in this tab, where Google returns, tells a cancelled Google sign-in
// apart from a link that no longer works.
const KEY = 'pv.signInWithGoogle'

export function rememberGoogleAttempt() {
  try {
    sessionStorage.setItem(KEY, '1')
  } catch {
    // Blocked storage: a Google error is then shown as a link that does not work.
  }
}

export function forgetGoogleAttempt() {
  try {
    sessionStorage.removeItem(KEY)
  } catch {
    // Blocked storage: nothing was kept either.
  }
}

/** Whether the neighbor is coming back from Google; asking clears the mark. */
export function takeGoogleAttempt(): boolean {
  try {
    const marked = sessionStorage.getItem(KEY) !== null
    sessionStorage.removeItem(KEY)
    return marked
  } catch {
    return false
  }
}
