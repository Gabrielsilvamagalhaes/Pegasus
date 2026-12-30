import { readFileSync } from 'node:fs'
import { type Plugin, transformWithOxc } from 'vite'
import words from '../src/locales/en/opening.json'

const boot = new URL('../src/services/opening/bootOpening.ts', import.meta.url)

/** How the script in the page calls bootOpening. The runtime is the one that Wails serves. */
const start = `bootOpening({
  document,
  storage: localStorage,
  isCalm: matchMedia('(prefers-reduced-motion: reduce)').matches,
  setTimeout: (callback, wait) => setTimeout(callback, wait),
  reload: () => location.reload(),
  close: () => import('/wails/runtime.js').then(({ Window }) => Window.Close()),
})`

/** The script as text of a page: it has no imports left, and exports nothing. */
async function bootScript(): Promise<string> {
  const { code } = await transformWithOxc(readFileSync(boot, 'utf8'), 'bootOpening.ts', {
    sourcemap: false,
  })
  return `{\n${code.replace(/^export /gm, '')}\n${start}\n}`
}

/** Puts the texts of locales/en/opening.json where the page has `{{opening.<key>}}`. */
export function fillWords(page: string): string {
  const known: Record<string, unknown> = words
  return page.replace(/\{\{opening\.(\w+)\}\}/g, (_, key: string) => {
    const text = known[key]
    if (typeof text === 'string') return text
    throw new Error(`invalid text in index.html: ${key}; expected a key of opening.json`)
  })
}

/**
 * Writes into index.html what shows before the bundle is loaded, or when it never is: the
 * script and the texts of the opening.
 *
 * @example defineConfig({ plugins: [vue(), openingPage()] })
 */
export function openingPage(): Plugin {
  return {
    name: 'pegasus-opening-page',
    transformIndexHtml: async (page) => {
      const script = await bootScript()
      return fillWords(page).replace('/* bootOpening */', () => script)
    },
  }
}
