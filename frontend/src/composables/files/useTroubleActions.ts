import { type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { TextDifference } from '../../services/files/editorKit'
import type { FilesService } from '../../services/files/filesService'
import type { FileTroubleAction } from '../../services/files/fileTrouble'
import type { TerminalClipboard } from '../../services/terminal/terminalClipboard'
import type { OpenFile } from '../../types/files/openFile'
import type { SessionTab } from '../../types/tabs/tab'
import type { FileTexts } from './useFileTexts'

/** What the buttons under a trouble do. */
export interface TroubleActions {
  /** The two texts on screen, one beside the other. */
  difference: ShallowRef<TextDifference | null>
  /** The file whose copy is given a path. */
  copied: ShallowRef<OpenFile | null>
  /** Why the last button did nothing. */
  troubleOfAction: Ref<CallFailure | null>
  run(file: OpenFile, action: FileTroubleAction): Promise<void>
}

/** What the buttons work with. */
export interface TroubleActionsReach {
  service: FilesService
  clipboard: TerminalClipboard
  texts: FileTexts
  tab: () => SessionTab
}

type TroubleSteps = Record<FileTroubleAction, (file: OpenFile) => Promise<void>>

function troubleSteps(
  { service, clipboard, texts, tab }: TroubleActionsReach,
  { difference, copied }: Pick<TroubleActions, 'difference' | 'copied'>,
): TroubleSteps {
  const textOf = (file: OpenFile) => file.buffer?.toSave().text ?? ''
  const showDifference = async (file: OpenFile) => {
    const { path, text, version } = await service.openFile(tab().sessionId, file.path)
    // Saving over it now means over what the user is about to see.
    if (file.trouble)
      file.trouble = { ...file.trouble, params: { ...file.trouble.params, version } }
    difference.value = { path, theirs: text, mine: textOf(file) }
  }
  return {
    difference: showDifference,
    theirs: texts.loadTheirs,
    mine: texts.saveOver,
    again: texts.saveOver,
    copyElsewhere: async (file) => {
      copied.value = file
    },
    copyText: (file) => clipboard.write(textOf(file)),
    download: (file) => service.downloadFile(tab().sessionId, file.path),
    retry: (file) => texts.open(file.tabId, file.path),
    retrySave: texts.save,
  }
}

/**
 * Lets the user go on after a file was not opened or saved.
 *
 * @example const { run } = useTroubleActions({ service, clipboard, texts, tab }); await run(file, 'mine')
 */
export function useTroubleActions(reach: TroubleActionsReach): TroubleActions {
  const difference = shallowRef<TextDifference | null>(null)
  const copied = shallowRef<OpenFile | null>(null)
  const troubleOfAction = ref<CallFailure | null>(null)
  const steps = troubleSteps(reach, { difference, copied })
  return {
    difference,
    copied,
    troubleOfAction,
    run: async (file, action) => {
      troubleOfAction.value = null
      try {
        await steps[action](file)
      } catch (error) {
        troubleOfAction.value = readCallFailure(error)
      }
    },
  }
}
