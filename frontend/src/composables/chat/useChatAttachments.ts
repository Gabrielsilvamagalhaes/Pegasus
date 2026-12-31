import { type ComputedRef, computed, onScopeDispose, type Ref, ref, shallowRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { AttachmentService } from '../../services/chat/attachmentService'
import { pasteContent, readPaste } from '../../services/chat/pastedFiles'
import { type ChatTray, useChatAttachmentStore } from '../../stores/chat/useChatAttachmentStore'
import type { AttachmentId, AttachmentOutcome } from '../../types/chat/attachment'
import type { ChatAgentNumber } from '../../types/chatagents/chatAgent'

/** The files of the next message, and the ways to attach them. */
export interface ChatAttachments {
  /** Whether files can be attached here at all. */
  isOffered: boolean
  tray: ComputedRef<ChatTray>
  /** Whether files are on their way to the message, which must wait for them. */
  isAttaching: Readonly<Ref<boolean>>
  /** Why the dialog did not open, or null. */
  failure: Readonly<Ref<CallFailure | null>>
  choose(): Promise<void>
  /** Attaches what a paste brings. One with text alone goes its usual way. */
  paste(event: ClipboardEvent): Promise<void>
  remove(id: AttachmentId): void
  /** Forgets what an agent that is closed would have been sent. */
  forgetAgent(agent: ChatAgentNumber): void
  dismissRefusals(): void
}

type Attach = (held: readonly AttachmentId[]) => Promise<AttachmentOutcome>

/** Attaches one pick after the other, so that each knows what the message has by then. */
function useAttachQueue(agent: () => ChatAgentNumber) {
  const store = useChatAttachmentStore()
  const waiting = ref(0)
  const failure = shallowRef<CallFailure | null>(null)
  let last: Promise<void> = Promise.resolve()

  async function attachTo(number: ChatAgentNumber, attach: Attach): Promise<void> {
    failure.value = null
    try {
      store.put(number, await attach(store.trayOf(number).files.map(({ id }) => id)))
    } catch (error) {
      failure.value = readCallFailure(error)
    }
    waiting.value -= 1
  }
  function add(attach: Attach): Promise<void> {
    const number = agent()
    waiting.value += 1
    last = last.then(() => attachTo(number, attach))
    return last
  }
  return { add, failure, isAttaching: computed(() => waiting.value > 0) }
}

/**
 * Attaches files to the next message of the agent in front. Without the service, nothing
 * is offered and a paste is left alone.
 *
 * @example const { tray, choose, paste } = useChatAttachments(service, () => 1)
 */
export function useChatAttachments(
  service: AttachmentService | null,
  agent: () => ChatAgentNumber,
): ChatAttachments {
  const { t } = useI18n()
  const store = useChatAttachmentStore()
  const { add, failure, isAttaching } = useAttachQueue(agent)

  function forget(number: ChatAgentNumber, ids: readonly AttachmentId[]): void {
    store.takeOff(number, ids)
    for (const id of ids) {
      store.forgetPicture(id)
      // Kept there, it only takes memory until newer ones push it out.
      service?.remove(id).catch(() => {})
    }
  }
  async function attachFiles(pasted: File[], held: readonly AttachmentId[]) {
    if (!service || !pasted.length) return { files: [], refusals: [] }
    const { files, refusals } = await readPaste(pasted, t('attachments.pastedImage'))
    const outcome = await service.attachPasted(files, held)
    return { files: outcome.files, refusals: [...refusals, ...outcome.refusals] }
  }
  async function paste(event: ClipboardEvent): Promise<void> {
    const content = pasteContent(event.clipboardData)
    if (!service || content === 'text') return
    event.preventDefault()
    if (content === 'copiedFiles') return add((held) => service.attachCopied(held))
    // Both must be read now: after the event the clipboard is closed.
    const files = [...(event.clipboardData?.files ?? [])]
    const images = content === 'files' ? files : service.copiedImages()
    await add(async (held) => attachFiles(await images, held))
  }
  if (service) {
    onScopeDispose(service.onDropped((id) => add((held) => service.attachDropped(id, held))))
  }
  return {
    isOffered: service !== null,
    tray: computed(() => store.trayOf(agent())),
    isAttaching,
    failure,
    choose: async () => {
      if (service) await add((held) => service.choose(held))
    },
    paste,
    remove: (id) => forget(agent(), [id]),
    forgetAgent: (number) =>
      forget(
        number,
        store.trayOf(number).files.map(({ id }) => id),
      ),
    dismissRefusals: () => store.forgetRefusals(agent()),
  }
}
