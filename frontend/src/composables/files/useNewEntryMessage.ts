import { type ComputedRef, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { checkNewName, type NewNameVerdict } from '../../services/files/newEntryName'
import { shownText } from '../../services/files/shownText'
import type { FolderTree } from '../../types/files/folderTree'
import type { EntryNaming } from './useEntryNaming'
import { useFilesFailureText } from './useFilesFailureText'

/** What is said about the name of a new entry while it is typed. */
export interface NewEntryMessage {
  verdict: ComputedRef<NewNameVerdict>
  /** Empty when there is nothing to say. */
  message: ComputedRef<string>
  isWrong: ComputedRef<boolean>
}

/**
 * Checks the typed name against the tree, and puts what the server said before that.
 *
 * @example const { message, isWrong } = useNewEntryMessage(naming, () => tree, () => '/srv')
 */
export function useNewEntryMessage(
  { draft, failure }: Pick<EntryNaming, 'draft' | 'failure'>,
  tree: () => FolderTree,
  folder: () => string,
): NewEntryMessage {
  const { t } = useI18n()
  const textOf = useFilesFailureText()
  const verdict = computed(() => checkNewName(tree().folders, folder(), draft.value))
  const message = computed(() => {
    if (failure.value) return textOf(failure.value)
    const { state, missing } = verdict.value
    if (state === 'taken') return t('files.newEntry.taken', { name: shownText(draft.value) })
    if (state === 'invalid') return t('files.newEntry.invalid')
    const folders = shownText(missing.join('/'))
    return missing.length ? t('files.newEntry.missing', { folders }, missing.length) : ''
  })
  return {
    verdict,
    message,
    isWrong: computed(
      () => failure.value !== null || ['taken', 'invalid'].includes(verdict.value.state),
    ),
  }
}
