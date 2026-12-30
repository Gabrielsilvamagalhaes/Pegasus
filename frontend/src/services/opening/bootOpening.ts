import type { OpeningDelay, OpeningPhase } from '../../types/opening/opening'

/** The parts of the page that the start of the window needs. */
export interface OpeningPage {
  document: Document
  storage: Pick<Storage, 'getItem'>
  isCalm: boolean
  setTimeout(callback: () => void, milliseconds: number): unknown
  reload(): void
  close(): void
}

/**
 * Shows the opening before the rest of Pegasus is loaded, in the colors that the window
 * last had. Says when loading takes long, and when it failed.
 *
 * openingPage.ts writes it into index.html, so that it runs when nothing else does: it
 * can import types only.
 *
 * @example bootOpening({ document, storage: localStorage, isCalm, setTimeout, reload, close })
 */
export function bootOpening(page: OpeningPage): void {
  const root = page.document.documentElement
  const { dataset } = root

  function wearLastLook(): void {
    try {
      // Written by rememberLook.ts.
      const look = JSON.parse(page.storage.getItem('pegasus.look') ?? '{}')
      if (typeof look.style === 'string') root.style.cssText = look.style
      if (typeof look.material === 'string') dataset.material = look.material
      if (typeof look.light === 'string') dataset.light = look.light
    } catch {
      // The colors of styles/base.css do.
    }
  }

  function phase(): OpeningPhase {
    // Written by openingStorage.ts.
    if (page.storage.getItem('pegasus.opening') === 'off') return 'off'
    return page.isCalm ? 'calm' : 'wing'
  }

  function sayAfter(milliseconds: number, delay: OpeningDelay): void {
    page.setTimeout(() => {
      const isLoading = dataset.opening !== undefined && dataset.opening !== 'arriving'
      if (isLoading) dataset.openingLoad = delay
    }, milliseconds)
  }

  function onClick({ target }: Event): void {
    const button = target instanceof Element ? target.closest('#opening button') : null
    if (button?.getAttribute('name') === 'reload-window') page.reload()
    else if (button) page.close()
  }

  wearLastLook()
  dataset.opening = phase()
  sayAfter(2_000, 'slow')
  sayAfter(10_000, 'failed')
  page.document.addEventListener('click', onClick)
}
