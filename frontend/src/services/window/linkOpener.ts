import type { InjectionKey } from 'vue'

/** Opens addresses in the browser of the user. */
export interface LinkOpener {
  open(address: string): Promise<void>
}

/** The part of the Wails browser API this service uses. */
export interface BrowserRuntime {
  OpenURL(address: string): PromiseLike<void>
}

/** Other schemes can start a program with what stands in the address. */
const schemes = ['http:', 'https:']

/**
 * Creates the opener. It takes web addresses alone: an agent wrote them, and it read
 * them on a server.
 *
 * @example createWailsLinkOpener(Browser).open('https://example.org/docs')
 */
export function createWailsLinkOpener(runtime: BrowserRuntime): LinkOpener {
  return {
    open: async (address) => {
      if (!schemes.includes(URL.parse(address)?.protocol ?? '')) {
        throw new Error(`invalid link: ${address}; expected an http or https address`)
      }
      await runtime.OpenURL(address)
    },
  }
}

/**
 * Injects the opener.
 *
 * @example const links = inject(linkOpenerKey, null)
 */
export const linkOpenerKey: InjectionKey<LinkOpener> = Symbol('LinkOpener')
