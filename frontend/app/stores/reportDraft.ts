import type { CreateReportData, SimilarReport } from '~/api/types.gen'

const STORAGE_KEY = 'pv:report-draft'

export const TITLE_MAX_LENGTH = 100
export const DETAILS_MAX_LENGTH = 1000
export const REFERENCE_MAX_LENGTH = 150
export const AUTHOR_NAME_MAX_LENGTH = 40
export const PHOTO_MAX_COUNT = 3
export const STEP_COUNT = 3

export interface Step1Errors {
  category?: string
  title?: string
}

export interface Step2Errors {
  photos?: string
  location?: string
}

export interface DraftLocation {
  lat: number
  lng: number
}

export interface DraftPhoto {
  id: string
  blob: Blob
  /** Object URL for the thumbnail; revoked when the photo is removed. */
  url: string
}

export interface AddPhotosResult {
  /** At least one file could not be read as an image. */
  failed: boolean
  /** Some files were left out because the report already has the maximum of photos. */
  overLimit: boolean
}

interface StoredDraft {
  category: string | null
  title: string
  details: string
  step: number
  location: DraftLocation | null
  reference: string
  authorName: string
  postAnonymously: boolean
  photoIds: string[]
}

function isCoordinate(value: unknown, limit: number): value is number {
  return typeof value === 'number' && Number.isFinite(value) && Math.abs(value) <= limit
}

function roundCoordinate(value: number): number {
  return Math.round(value * 1e6) / 1e6
}

/** Reads the stored draft, ignoring anything unknown or malformed. */
function readStored(): Partial<StoredDraft> {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (!raw) return {}
    const data: unknown = JSON.parse(raw)
    if (typeof data !== 'object' || data === null) return {}
    const { category, title, details, step, location, reference, authorName, postAnonymously, photoIds } = data as Record<string, unknown>
    const place = typeof location === 'object' && location !== null ? location as Record<string, unknown> : null
    return {
      ...(typeof category === 'string' && { category }),
      ...(typeof title === 'string' && { title: title.slice(0, TITLE_MAX_LENGTH) }),
      ...(typeof details === 'string' && { details: details.slice(0, DETAILS_MAX_LENGTH) }),
      ...(Number.isInteger(step) && (step as number) >= 1 && (step as number) <= STEP_COUNT && { step: step as number }),
      ...(place && isCoordinate(place.lat, 90) && isCoordinate(place.lng, 180) && { location: { lat: place.lat, lng: place.lng } }),
      ...(typeof reference === 'string' && { reference: reference.slice(0, REFERENCE_MAX_LENGTH) }),
      ...(typeof authorName === 'string' && { authorName: authorName.slice(0, AUTHOR_NAME_MAX_LENGTH) }),
      ...(typeof postAnonymously === 'boolean' && { postAnonymously }),
      ...(Array.isArray(photoIds) && { photoIds: photoIds.filter((id): id is string => typeof id === 'string').slice(0, PHOTO_MAX_COUNT) })
    }
  } catch {
    return {}
  }
}

function writeStored(draft: StoredDraft) {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(draft))
  } catch {
    // Storage is blocked or full: the form keeps working, it just cannot be restored later.
  }
}

export const useReportDraftStore = defineStore('reportDraft', () => {
  const stored = readStored()

  const category = ref<string | null>(stored.category ?? null)
  const title = ref(stored.title ?? '')
  const details = ref(stored.details ?? '')
  const step = ref(stored.step ?? 1)
  const location = ref<DraftLocation | null>(stored.location ?? null)
  const reference = ref(stored.reference ?? '')
  /** Public name chosen on step 3; empty means the report appears as «Vecino anónimo». */
  const authorName = ref(stored.authorName ?? '')
  /** With an account: «Reportar como anónimo» is on. Kept so leaving step 3 does not turn it off. */
  const postAnonymously = ref(stored.postAnonymously ?? false)
  const photos = ref<DraftPhoto[]>([])
  /** False until the stored photos have been read back from IndexedDB. */
  const ready = ref(false)

  /** Nearby reports the check found for this draft. In memory only, never stored. */
  const similar = ref<SimilarReport[]>([])
  const similarOpen = ref(false)
  /** Report the neighbor chose to join from the dialog. In memory only, so a reload returns to step 2. */
  const joinTarget = ref<SimilarReport | null>(null)

  /** Text of the aporte when joining a report: the title, plus the details when there are any. */
  const contributionText = computed(() => {
    const body = details.value.trim()
    return body ? `${title.value.trim()}\n\n${body}` : title.value.trim()
  })

  const storedPhotoIds = stored.photoIds ?? []

  // Until the photos are back, keep the stored ids so an early write does not forget them.
  watch([category, title, details, step, location, reference, authorName, postAnonymously, photos, ready], () => {
    writeStored({
      category: category.value,
      title: title.value,
      details: details.value,
      step: step.value,
      location: location.value,
      reference: reference.value,
      authorName: authorName.value,
      postAnonymously: postAnonymously.value,
      photoIds: ready.value ? photos.value.map(photo => photo.id) : storedPhotoIds
    })
  }, { deep: true })

  function toDraftPhoto(id: string, blob: Blob): DraftPhoto {
    return { id, blob, url: URL.createObjectURL(blob) }
  }

  /** Set by reset(), so photos still being read back do not return to an emptied draft. */
  let discarded = false

  async function restorePhotos() {
    const available = new Map((await loadStoredPhotos()).map(photo => [photo.id, photo.blob]))
    if (discarded) {
      ready.value = true
      return
    }
    // Anything not in the stored order is an orphan from an earlier session.
    photos.value = storedPhotoIds
      .filter(id => available.has(id))
      .map(id => toDraftPhoto(id, available.get(id)!))
    ready.value = true
  }

  if (import.meta.client) restorePhotos()
  else ready.value = true

  /** Processes the files one at a time and keeps those that fit, up to PHOTO_MAX_COUNT. */
  async function addPhotos(files: File[]): Promise<AddPhotosResult> {
    const result: AddPhotosResult = { failed: false, overLimit: false }
    for (const file of files) {
      if (photos.value.length >= PHOTO_MAX_COUNT) {
        result.overLimit = true
        break
      }
      try {
        const blob = await processPhoto(file)
        const photo = toDraftPhoto(crypto.randomUUID(), blob)
        photos.value.push(photo)
        await storePhoto({ id: photo.id, blob })
      } catch {
        result.failed = true
      }
    }
    return result
  }

  async function removePhoto(id: string) {
    const photo = photos.value.find(item => item.id === id)
    if (!photo) return
    photos.value = photos.value.filter(item => item.id !== id)
    URL.revokeObjectURL(photo.url)
    await deleteStoredPhoto(id)
  }

  function setLocation(position: DraftLocation) {
    location.value = { lat: roundCoordinate(position.lat), lng: roundCoordinate(position.lng) }
  }

  function validateStep1(): Step1Errors {
    const errors: Step1Errors = {}
    if (!category.value) errors.category = 'Elige una categoría.'
    if (!title.value.trim()) errors.title = 'Cuéntanos qué pasa.'
    return errors
  }

  function validateStep2(): Step2Errors {
    const errors: Step2Errors = {}
    if (photos.value.length === 0) errors.photos = 'Agrega al menos una foto.'
    if (!location.value) errors.location = 'Marca el lugar en el mapa.'
    return errors
  }

  /**
   * Builds the `createReport` request body from the draft, or null while a step
   * is incomplete. Optional text left empty is left out of the request.
   */
  function publishInput(author: { showName: boolean }): CreateReportData['body'] | null {
    if (!category.value || !title.value.trim() || !location.value || photos.value.length === 0) return null
    const name = author.showName ? authorName.value.trim().slice(0, AUTHOR_NAME_MAX_LENGTH) : ''
    return {
      category: category.value,
      title: title.value.trim(),
      latitude: location.value.lat,
      longitude: location.value.lng,
      photos: photos.value.map(photo => photo.blob),
      ...(details.value.trim() && { details: details.value.trim() }),
      ...(reference.value.trim() && { reference: reference.value.trim() }),
      ...(name && { authorName: name })
    }
  }

  /** Clears a category the API no longer offers, keeping the rest of the draft. */
  function pruneCategory(validSlugs: string[]) {
    if (category.value !== null && !validSlugs.includes(category.value)) category.value = null
  }

  /** True when the neighbor wrote or chose something worth keeping or discarding. */
  const hasData = computed(() =>
    category.value !== null
    || title.value.trim() !== ''
    || details.value.trim() !== ''
    || photos.value.length > 0
    || location.value !== null
    || reference.value.trim() !== ''
  )

  /** Empties the draft; the watcher above overwrites the stored copy with the empty one. */
  function reset() {
    discarded = true
    category.value = null
    title.value = ''
    details.value = ''
    step.value = 1
    location.value = null
    reference.value = ''
    authorName.value = ''
    postAnonymously.value = false
    similar.value = []
    similarOpen.value = false
    joinTarget.value = null
    photos.value.forEach(photo => URL.revokeObjectURL(photo.url))
    photos.value = []
    clearStoredPhotos()
  }

  return {
    category, title, details, step, location, reference, authorName, postAnonymously, photos, ready,
    similar, similarOpen, joinTarget, contributionText,
    hasData, validateStep1, validateStep2, publishInput, pruneCategory, addPhotos, removePhoto, setLocation, reset
  }
})
