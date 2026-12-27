import { createI18n, type I18n } from 'vue-i18n'

/** The messages of one feature, nested as in its JSON file. */
export interface FeatureMessages {
  [key: string]: string | FeatureMessages
}

const englishFiles = import.meta.glob<FeatureMessages>('./en/*.json', {
  eager: true,
  import: 'default',
})

/**
 * Joins one JSON file per feature into a dictionary keyed by file name, so
 * `en/terminal.json` holds every key that starts with `terminal.`.
 *
 * @example mergeFeatureMessages({ './en/hosts.json': { add: 'Add host' } }) // { hosts: { add: ... } }
 */
export function mergeFeatureMessages(
  files: Record<string, FeatureMessages>,
): Record<string, FeatureMessages> {
  const named = Object.entries(files).map(([path, messages]) => [featureOf(path), messages])
  return Object.fromEntries(named)
}

function featureOf(path: string): string {
  const feature = /([^/]+)\.json$/.exec(path)?.[1]
  if (!feature) {
    throw new Error(`invalid locale file: ${path}; expected ./en/<feature>.json`)
  }
  return feature
}

/**
 * Creates the i18n plugin with every feature's English messages.
 *
 * @example app.use(createTranslations())
 */
export function createTranslations(): I18n {
  return createI18n({
    legacy: false,
    locale: 'en',
    fallbackLocale: 'en',
    messages: { en: mergeFeatureMessages(englishFiles) },
  })
}
