import { StreamLanguage, type StreamParser } from '@codemirror/language'
import type { Extension } from '@codemirror/state'
import type { LanguageName } from './languageNames'

function streamed(parser: StreamParser<unknown>): Extension {
  return StreamLanguage.define(parser)
}

/** Each in a file of its own, which is read when the first text in it is opened. */
const loaders: Record<LanguageName, () => Promise<Extension>> = {
  css: async () => (await import('@codemirror/lang-css')).css(),
  dockerfile: async () =>
    streamed((await import('@codemirror/legacy-modes/mode/dockerfile')).dockerFile),
  go: async () => (await import('@codemirror/lang-go')).go(),
  html: async () => (await import('@codemirror/lang-html')).html(),
  javascript: async () => (await import('@codemirror/lang-javascript')).javascript({ jsx: true }),
  json: async () => (await import('@codemirror/lang-json')).json(),
  markdown: async () => (await import('@codemirror/lang-markdown')).markdown(),
  nginx: async () => streamed((await import('@codemirror/legacy-modes/mode/nginx')).nginx),
  php: async () => (await import('@codemirror/lang-php')).php(),
  properties: async () =>
    streamed((await import('@codemirror/legacy-modes/mode/properties')).properties),
  python: async () => (await import('@codemirror/lang-python')).python(),
  shell: async () => streamed((await import('@codemirror/legacy-modes/mode/shell')).shell),
  sql: async () => (await import('@codemirror/lang-sql')).sql(),
  toml: async () => streamed((await import('@codemirror/legacy-modes/mode/toml')).toml),
  typescript: async () =>
    (await import('@codemirror/lang-javascript')).javascript({ jsx: true, typescript: true }),
  yaml: async () => (await import('@codemirror/lang-yaml')).yaml(),
}

/**
 * Loads the colours of a language.
 *
 * @example view.dispatch({ effects: language.reconfigure(await loadLanguage('yaml')) })
 */
export function loadLanguage(name: LanguageName): Promise<Extension> {
  return loaders[name]()
}
