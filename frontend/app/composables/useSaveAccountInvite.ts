export interface SaveAccountInvite {
  reportId: string
  kind: 'published' | 'joined'
}

/**
 * Tells the report page that a guest just published or joined it, so it can invite them to save the
 * account. It lives only in memory: a reload or a later visit starts without it.
 */
export function useSaveAccountInvite() {
  return useState<SaveAccountInvite | null>('save-account-invite', () => null)
}
