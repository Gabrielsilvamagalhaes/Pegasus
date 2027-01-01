import { defineStore } from 'pinia'
import { type Ref, reactive, ref } from 'vue'
import type {
  AttachedFile,
  AttachmentId,
  AttachmentOutcome,
  AttachmentRefusal,
  ChatAttachment,
} from '../../types/chat/attachment'
import type { ChatAgentNumber } from '../../types/chatagents/chatAgent'

/** What waits for the next message to an agent. */
export interface ChatTray {
  readonly files: readonly AttachedFile[]
  /** What was not attached the last time, until the user reads it. */
  readonly refusals: readonly AttachmentRefusal[]
}

/** The files of the chat that outlive its panel. */
export interface ChatAttachmentStore {
  /** The image the user looks at, or null. */
  seen: Ref<ChatAttachment | null>
  trayOf(agent: ChatAgentNumber): ChatTray
  put(agent: ChatAgentNumber, outcome: AttachmentOutcome): void
  /** Puts the files of a message that was not read before those that wait by now. */
  putBack(agent: ChatAgentNumber, files: readonly ChatAttachment[]): void
  /** Takes files off, once they are sent or not wanted any more. */
  takeOff(agent: ChatAgentNumber, ids: readonly AttachmentId[]): void
  forgetRefusals(agent: ChatAgentNumber): void
  /** The image as a data URL, or empty: only what this window attached is kept. */
  pictureOf(id: AttachmentId): string
  forgetPicture(id: AttachmentId): void
}

/** How many images stay in memory, so that a long chat does not fill it. */
const mostPictures = 40

const emptyTray: ChatTray = { files: [], refusals: [] }

/**
 * Keeps the attached files of each agent as long as the window lives, and the images of
 * what was sent, which the backend keeps by name alone.
 *
 * @example const { files } = useChatAttachmentStore().trayOf(1)
 */
export const useChatAttachmentStore = defineStore('chatAttachments', (): ChatAttachmentStore => {
  const trays = reactive(new Map<ChatAgentNumber, ChatTray>())
  const pictures = reactive(new Map<AttachmentId, string>())
  const trayOf = (agent: ChatAgentNumber) => trays.get(agent) ?? emptyTray

  function keepPicture({ id, preview }: AttachedFile): void {
    if (!preview) return
    pictures.set(id, preview)
    const [oldest] = pictures.keys()
    if (pictures.size > mostPictures && oldest) pictures.delete(oldest)
  }
  return {
    seen: ref(null),
    trayOf,
    put: (agent, { files, refusals }) => {
      files.forEach(keepPicture)
      trays.set(agent, { files: [...trayOf(agent).files, ...files], refusals })
    },
    putBack: (agent, files) => {
      const { files: held, refusals } = trayOf(agent)
      const back = files.map((file) => ({ ...file, preview: pictures.get(file.id) ?? '' }))
      trays.set(agent, { files: [...back, ...held], refusals })
    },
    takeOff: (agent, ids) => {
      const { files, refusals } = trayOf(agent)
      trays.set(agent, { files: files.filter(({ id }) => !ids.includes(id)), refusals })
    },
    forgetRefusals: (agent) => void trays.set(agent, { ...trayOf(agent), refusals: [] }),
    pictureOf: (id) => pictures.get(id) ?? '',
    forgetPicture: (id) => void pictures.delete(id),
  }
})
