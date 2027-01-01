import { type ComputedRef, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { nameOf } from '../../services/files/filePath'
import { shownText } from '../../services/files/shownText'
import type { OpenFile } from '../../types/files/openFile'
import { savesAsRoot } from './rootTexts'

/** What there is to say about sudo beside the path of a file. */
export interface SudoLine {
  text: string
  /** Something was just saved. */
  isDone: boolean
}

type LineKey = [key: string, params?: Record<string, string>]

/** The text about what owns a file or a folder, as far as it is known to be another user. */
function ownedKey(state: 'locked' | 'creation', owner: string, user: string, name = ''): LineKey {
  if (!owner || owner === user) return [`${state}.closed`, { user }]
  return [`${state}.owned`, { owner: shownText(owner), name: shownText(name) }]
}

function doneKey({ done }: OpenFile): LineKey {
  if (!done?.creation) return ['done.saved']
  const { owner, folder } = done.creation
  return owner === 'root'
    ? ['done.createdLikeFolder', { name: shownText(nameOf(folder)) }]
    : ['done.created']
}

function lineKey(file: OpenFile, user: string): LineKey {
  const { creation, lockedBy } = file
  if (file.done && !file.isChanged) return doneKey(file)
  if (creation) return ownedKey('creation', creation.owner, user, nameOf(creation.folder) || '/')
  return ownedKey('locked', lockedBy, user)
}

/**
 * Says that saving a file uses sudo, and for a moment that it did. Null for a file that the
 * user saves without it.
 *
 * @example const line = useSudoLine(() => props.file, () => props.user)
 */
export function useSudoLine(
  file: () => OpenFile,
  user: () => string,
): ComputedRef<SudoLine | null> {
  const { t } = useI18n()
  return computed(() => {
    const isDone = file().done !== null && !file().isChanged
    if (!isDone && (!savesAsRoot(file()) || !file().buffer)) return null
    const [key, params = {}] = lineKey(file(), user())
    return { text: t(`files.sudo.${key}`, params), isDone }
  })
}
