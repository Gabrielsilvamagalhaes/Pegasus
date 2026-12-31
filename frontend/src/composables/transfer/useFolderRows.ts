import { useI18n } from 'vue-i18n'
import { longSize } from '../../services/files/fileSize'
import { shownText } from '../../services/files/shownText'
import type { FileRowFacts } from '../../types/linediff/fileRow'
import type { FolderListName, FolderToCopy, OverwrittenFile } from '../../types/transfer/folder'
import type { TransferDirection } from '../../types/transfer/transfer'

/** How many folders that are created are named. */
const namedFolders = 4

/** The words for the lists of a folder to copy. */
export interface FolderRows {
  rowsOf(list: FolderListName, folder: FolderToCopy): FileRowFacts[]
  hintOf(list: FolderListName, folder: FolderToCopy): string
}

/**
 * Tells of every file in a folder what the user has to know of it.
 *
 * @example const { rowsOf } = useFolderRows(() => 'upload'); rowsOf('created', folder)
 */
export function useFolderRows(direction: () => TransferDirection): FolderRows {
  const { t } = useI18n()
  function overwrittenRow(file: OverwrittenFile): FileRowFacts {
    const sizes = { before: longSize(file.beforeSize), after: longSize(file.size) }
    const detail = t('transfer.folder.sizes', sizes)
    // Nothing on this computer can be undone, which is said once above the list.
    if (file.canUndo || direction() === 'download') return { ...file, detail }
    return { ...file, detail, note: t('transfer.folder.noUndo'), isWarning: true }
  }
  function newFoldersText({ newFolders }: FolderToCopy): string {
    if (newFolders.length === 0) return ''
    const shown = newFolders.slice(0, namedFolders).map(shownText).join(', ')
    const count = newFolders.length - namedFolders
    const names = count > 0 ? t('transfer.folder.moreFolders', { names: shown, count }) : shown
    return ` ${t('transfer.folder.newFolders', { names }, newFolders.length)}`
  }
  return {
    rowsOf: (list, folder) => {
      if (list === 'overwritten') return folder.overwritten.map(overwrittenRow)
      if (list === 'leftOut') {
        return folder.leftOut.map(({ name, reason }) => ({
          name,
          detail: t(`transfer.leftOut.${reason}`),
        }))
      }
      return folder[list].map(({ name, size }) => ({ name, detail: longSize(size) }))
    },
    hintOf: (list, folder) => {
      if (list === 'leftOut') return t('transfer.folder.hint.leftOut')
      const hint = t(`transfer.folder.hint.${list}.${direction()}`)
      return list === 'created' ? hint + newFoldersText(folder) : hint
    },
  }
}
