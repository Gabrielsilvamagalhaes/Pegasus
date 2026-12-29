import { useI18n } from 'vue-i18n'
import type { EditorKit, EditorPhrases, LoadEditorKit } from '../../services/files/editorKit'

/** Each English text of CodeMirror and the key of ours, under `files.editor.phrases`. */
const phraseKeys = {
  Find: 'find',
  Replace: 'replaceWith',
  next: 'next',
  previous: 'previous',
  all: 'all',
  'match case': 'matchCase',
  regexp: 'regexp',
  'by word': 'byWord',
  replace: 'replace',
  'replace all': 'replaceAll',
  close: 'close',
  'Go to line': 'goToLine',
  go: 'go',
  'Control character': 'controlCharacter',
  '$ unchanged lines': 'unchangedLines',
} as const

/**
 * Returns the loader of the editor with the words of the interface in it.
 *
 * @example const loadKit = useEditorKit(injectRequired(editorKitKey))
 */
export function useEditorKit(load: LoadEditorKit): () => Promise<EditorKit> {
  const { t } = useI18n()
  return () => {
    const phrases: EditorPhrases = {}
    for (const [text, key] of Object.entries(phraseKeys)) {
      phrases[text] = t(`files.editor.phrases.${key}`)
    }
    return load(phrases)
  }
}
