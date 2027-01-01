import { shallowReactive, watch } from 'vue'
import type { CallFailure } from '../../services/callFailure'
import { attemptAsRoot, type CallHolder } from './sudoCalls'
import type { FolderTreeReader } from './useFolderTree'

/** The folder that is being opened by sudo. */
export interface FolderUnlock extends CallHolder {
  path: string
}

/**
 * Opens folders that are closed to the user, one at a time. Why one did not open goes to
 * `explain`, and the question for the password stays in `unlock`.
 *
 * @example const { unlock, openAsRoot } = useFolderUnlock(reader, explain); await openAsRoot('/root')
 */
export function useFolderUnlock(
  reader: FolderTreeReader,
  explain: (failure: CallFailure | null) => void,
): { unlock: FolderUnlock; openAsRoot(path: string): Promise<void> } {
  const unlock = shallowReactive<FolderUnlock>({
    path: '',
    isBusy: false,
    trouble: null,
    question: null,
  })
  // The password is typed later, so a trouble does not always come from openAsRoot.
  watch(() => unlock.trouble, explain)
  return {
    unlock,
    openAsRoot: async (path) => {
      if (unlock.isBusy) return
      unlock.trouble = null
      unlock.path = path
      await attemptAsRoot(unlock, 'folder', (password) => reader.unfoldAsRoot(path, password))
    },
  }
}
