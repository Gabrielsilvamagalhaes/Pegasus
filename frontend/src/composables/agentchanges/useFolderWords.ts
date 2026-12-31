import { useI18n } from 'vue-i18n'
import { longSize } from '../../services/files/fileSize'
import { shownText } from '../../services/files/shownText'
import type { AgentChange, BatchOutcome } from '../../types/agentchanges/agentChange'
import type { FileRowFacts } from '../../types/linediff/fileRow'
import { type ChangedFolder, type FolderTurns, folderTurnsOf, nameInFolder } from './changeEntries'

/** How many files are named in a sentence. */
const namedFiles = 3

/** What is said of a folder that an agent copied. */
export interface FolderWords {
  /** How many files were overwritten and how many are new. */
  countsOf(folder: ChangedFolder): string
  /** What undo or redo does, or why there is none. */
  statusOf(folder: ChangedFolder): string
  /** Which files the last undo or redo left as they were, one sentence for each reason. */
  leftOf(folder: ChangedFolder, outcome: BatchOutcome): string[]
  rowOf(folder: ChangedFolder, file: AgentChange): FileRowFacts
}

/**
 * Tells what an agent did to a folder, and what can be done about it.
 *
 * @example const { statusOf } = useFolderWords(); statusOf(entry.folder)
 */
export function useFolderWords(): FolderWords {
  const { t } = useI18n()
  const say = (key: string, count: number): string =>
    t(`agentchanges.folder.${key}`, { count: count.toLocaleString() }, count)
  function namesOf(folder: ChangedFolder, paths: string[]): string {
    const names = paths
      .slice(0, namedFiles)
      .map((path) => shownText(nameInFolder(folder.path, path)))
    const count = paths.length - namedFiles
    const shown = names.join(', ')
    return count > 0 ? t('agentchanges.folder.moreNames', { names: shown, count }) : shown
  }
  function stuckText(folder: ChangedFolder, stuck: AgentChange[]): string {
    const [first] = stuck
    if (!first) return ''
    const names = namesOf(
      folder,
      stuck.map(({ path }) => path),
    )
    const isTooLarge = stuck.every(({ missing }) => missing === 'too_large')
    return t(
      `agentchanges.folder.stuck.${isTooLarge ? 'tooLarge' : 'other'}`,
      { names },
      stuck.length,
    )
  }
  /** What was undone already. */
  function undoneText({ undoneReplaced, undoneCreated }: FolderTurns): string[] {
    if (undoneReplaced + undoneCreated === 0) return []
    return [
      `${t('agentchanges.state.undone')}.`,
      undoneReplaced > 0 ? say('undone.replaced', undoneReplaced) : '',
      undoneCreated > 0 ? say('undone.created', undoneCreated) : '',
      undoneCreated > 0 ? t('agentchanges.folder.emptyFolders') : '',
    ]
  }
  /** What undo does. */
  function aheadText({ replaced, created }: FolderTurns): string {
    if (replaced > 0 && created > 0) {
      return t('agentchanges.folder.undo.both', { replaced, created }, replaced)
    }
    if (replaced > 0) return say('undo.replaced', replaced)
    return created > 0 ? say('undo.created', created) : ''
  }
  function statusOf(folder: ChangedFolder): string {
    const turns = folderTurnsOf(folder.files)
    const host = folder.files[0]?.hostName ?? ''
    if (turns.reach === 'gone') return t('agentchanges.status.gone', { host })
    const sentences = [
      ...undoneText(turns),
      aheadText(turns),
      turns.reach === 'saved' ? t('agentchanges.status.notConnected', { host }) : '',
      stuckText(folder, turns.stuck),
    ]
    return sentences.filter(Boolean).join(' ')
  }
  function stateOf(file: AgentChange): string {
    if (file.undone) return t('agentchanges.state.undone')
    if (!file.canTurn) return t('agentchanges.state.missing')
    return file.created ? t('agentchanges.state.created') : ''
  }
  return {
    statusOf,
    countsOf: ({ files }) => {
      const created = files.filter((file) => file.created).length
      const counts = [
        created < files.length && say('overwritten', files.length - created),
        created > 0 && say('created', created),
      ]
      return counts.filter(Boolean).join(' ')
    },
    leftOf: (folder, { changed, failed }) =>
      [
        changed.length &&
          t('agentchanges.folder.changed', { names: namesOf(folder, changed) }, changed.length),
        failed.length &&
          t('agentchanges.folder.failed', { names: namesOf(folder, failed) }, failed.length),
      ].filter((text) => typeof text === 'string'),
    rowOf: (folder, file) => {
      const sizes = { before: longSize(file.beforeSize), after: longSize(file.size) }
      return {
        name: nameInFolder(folder.path, file.path),
        hasLines: file.hasLines && !file.created,
        added: file.added,
        removed: file.removed,
        detail: file.created ? sizes.after : t('transfer.folder.sizes', sizes),
        note: stateOf(file),
        isWarning: !file.undone && !file.canTurn,
      }
    },
  }
}
