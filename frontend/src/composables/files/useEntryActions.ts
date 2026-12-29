import { type Ref, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import { folderOf } from '../../services/files/filePath'
import type { FilesService } from '../../services/files/filesService'
import { shownText } from '../../services/files/shownText'
import type { TerminalClipboard } from '../../services/terminal/terminalClipboard'
import { useSidebarStore } from '../../stores/window/useSidebarStore'
import type { UploadOffer } from '../../types/files/files'
import type { EntryRow } from '../../types/files/folderTree'
import type { SessionTab } from '../../types/tabs/tab'
import { useFilesFailureText } from './useFilesFailureText'
import type { FileTexts } from './useFileTexts'
import type { FolderTreeReader } from './useFolderTree'

/** What an action on an entry had to say. */
export interface FilesNotice {
  text: string
  isFailure: boolean
}

/** An upload that waits for what to do with the names that are taken. */
export interface UploadChoice extends UploadOffer {
  folder: string
}

/** What the user can do with the files without a further question. */
export interface EntryActions {
  notice: Ref<FilesNotice | null>
  offer: Ref<UploadChoice | null>
  open(row: EntryRow): Promise<void>
  /** Goes to a folder in the terminal, or copies the command where that cannot be. */
  goToFolder(row: EntryRow): Promise<void>
  copyPath(path: string): Promise<void>
  download(path: string): Promise<void>
  upload(folder: string): Promise<void>
  /** Answers `offer`. Null uploads nothing. */
  answerOffer(replaces: boolean | null): Promise<void>
  explain(failure: CallFailure | null): void
}

/** What the actions work with. */
export interface EntryActionsReach {
  service: FilesService
  clipboard: TerminalClipboard
  texts: FileTexts
  reader: FolderTreeReader
  tab: () => SessionTab
}

function useNotice() {
  const { t } = useI18n()
  const textOf = useFilesFailureText()
  const notice = ref<FilesNotice | null>(null)
  const explain = (failure: CallFailure | null) => {
    notice.value = failure && { text: textOf(failure), isFailure: true }
  }
  return {
    notice,
    explain,
    say: (key: string, params: Record<string, string>) => {
      notice.value = { text: t(`files.notice.${key}`, params), isFailure: false }
    },
    /** Runs a call and says why it failed. */
    attempt: async (call: () => Promise<void>) => {
      notice.value = null
      await call().catch((error) => explain(readCallFailure(error)))
    },
  }
}

type Notice = ReturnType<typeof useNotice>

function useUpload({ service, tab }: EntryActionsReach, { attempt }: Notice) {
  const offer = ref<UploadChoice | null>(null)
  return {
    offer,
    upload: (folder: string) =>
      attempt(async () => {
        const chosen = await service.chooseUploads(tab().sessionId, folder)
        if (chosen.taken.length) offer.value = { ...chosen, folder }
        else if (chosen.names.length) await service.startUpload(chosen.id, false)
      }),
    answerOffer: (replaces: boolean | null) =>
      attempt(async () => {
        const answered = offer.value
        offer.value = null
        if (!answered) return
        if (replaces === null) await service.dropUpload(answered.id)
        else await service.startUpload(answered.id, replaces)
      }),
  }
}

function useFolderInTerminal({ service, clipboard, tab }: EntryActionsReach, said: Notice) {
  const sidebar = useSidebarStore()
  return (row: EntryRow) =>
    said.attempt(async () => {
      const folder = row.entry.kind === 'folder' ? row.path : folderOf(row.path)
      try {
        await service.goToFolder(tab().sessionId, folder)
        sidebar.uncover()
      } catch (error) {
        const { code, params } = readCallFailure(error)
        if (code !== 'files.not_at_prompt' || !params.command) throw error
        await clipboard.write(params.command)
        said.say('commandCopied', { command: params.command })
      }
    })
}

/**
 * The actions on the files that need no dialog of their own, and what they say.
 *
 * @example const { notice, download } = useEntryActions({ service, clipboard, texts, reader, tab })
 */
export function useEntryActions(reach: EntryActionsReach): EntryActions {
  const { service, clipboard, texts, reader, tab } = reach
  const said = useNotice()
  const sidebar = useSidebarStore()
  return {
    notice: said.notice,
    explain: said.explain,
    ...useUpload(reach, said),
    goToFolder: useFolderInTerminal(reach, said),
    open: async (row) => {
      reader.tree.value.current = row.path
      if (row.entry.kind === 'folder') return reader.toggle(row.path)
      sidebar.uncover()
      await texts.open(tab().tabId, row.path)
    },
    copyPath: (path) =>
      said.attempt(async () => {
        await clipboard.write(path)
        said.say('pathCopied', { path: shownText(path) })
      }),
    download: (path) => said.attempt(() => service.downloadFile(tab().sessionId, path)),
  }
}
