import { type ComputedRef, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { longSize } from '../../services/files/fileSize'
import { shownText } from '../../services/files/shownText'
import type { FolderCopy } from '../../types/foldercopy/folderCopy'

/** The two lines that tell how a copy goes. */
export interface FolderCopyWords {
  title: ComputedRef<string>
  detail: ComputedRef<string>
}

/**
 * Tells how the copy of a folder goes, or how it ended.
 *
 * @example const { title, detail } = useFolderCopyWords(() => props.copy)
 */
export function useFolderCopyWords(copy: () => FolderCopy): FolderCopyWords {
  const { t } = useI18n()
  const words = computed(() => {
    const { hostName, folder, current, files, doneFiles, bytes, doneBytes } = copy()
    const sizes = { size: longSize(bytes), doneSize: longSize(Math.min(doneBytes, bytes)) }
    const names = { host: hostName, folder: shownText(folder), name: shownText(current) }
    return { ...sizes, ...names, files: files.toLocaleString(), done: doneFiles.toLocaleString() }
  })
  const title = computed(() => {
    const { state, direction, files } = copy()
    const key = state === 'copying' || state === 'copied' ? state : 'ended'
    return t(`foldercopy.${direction}.${key}`, words.value, files)
  })
  function endedText(): string {
    const { state, direction, files, doneFiles, isUnsure } = copy()
    if (state === 'cut_off')
      return isUnsure ? t('foldercopy.cutOffUnsure', words.value) : t('foldercopy.cutOff')
    if (state === 'changed') return t(`foldercopy.${direction}.changed`, words.value)
    if (state === 'failed') return t('foldercopy.failed', words.value)
    if (isUnsure) return t('foldercopy.unsure', words.value)
    return doneFiles < files ? t('foldercopy.whole') : ''
  }
  function restText(): string {
    const { files, doneFiles, isUnsure } = copy()
    const rest = files - doneFiles - (isUnsure ? 1 : 0)
    return rest > 0 ? t('foldercopy.rest', rest) : ''
  }
  const detail = computed(() => {
    const { state, leftOut } = copy()
    if (state === 'copying') return t('foldercopy.now', words.value)
    if (state !== 'copied') return [endedText(), restText()].filter(Boolean).join(' ')
    const left = leftOut > 0 ? ` ${t('foldercopy.leftOut', leftOut)}` : ''
    return t('foldercopy.place', words.value) + left
  })
  return { title, detail }
}
