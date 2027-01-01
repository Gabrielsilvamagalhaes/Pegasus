import {
  type ComputedRef,
  computed,
  onScopeDispose,
  type Ref,
  ref,
  type ShallowRef,
  shallowRef,
} from 'vue'
import type { AgentsMdService } from '../../services/agentsmd/agentsMdService'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { EditorBuffer, EditorKit } from '../../services/files/editorKit'
import { type AgentsMdFile, maxAgentsMdBytes } from '../../types/agentsmd/agentsMdFile'
import type { HostId } from '../../types/hosts/host'

const changedCode = 'agentsmd.changed'

/** What the editor has of the file. */
interface EditedText {
  /** Null until the file was read. */
  file: ShallowRef<AgentsMdFile | null>
  buffer: ShallowRef<EditorBuffer | null>
  isChanged: Ref<boolean>
  /** How much the text has now. */
  bytes: Ref<number>
  take(theirs: AgentsMdFile): void
}

export interface AgentsMdEditor extends Omit<EditedText, 'take'> {
  isTooLong: ComputedRef<boolean>
  isBusy: Ref<boolean>
  /** Why the file was not read or not saved. */
  failure: ShallowRef<CallFailure | null>
  /** Whether another program changed the file, and there is text here that is not saved. */
  isConflict: ComputedRef<boolean>
  read(): Promise<void>
  /** Resolves to whether the file has the text now. */
  save(): Promise<boolean>
  /** Goes on with the text here, which the next save puts over the other one. */
  keepMine(): Promise<void>
  /** Puts the text of the file in the place of the one here. */
  loadTheirs(): Promise<void>
}

function useEditedText(kit: () => EditorKit): EditedText {
  const file = shallowRef<AgentsMdFile | null>(null)
  const buffer = shallowRef<EditorBuffer | null>(null)
  const isChanged = ref(false)
  const bytes = ref(0)
  function follow(text: EditorBuffer): void {
    isChanged.value = text.isChanged()
    bytes.value = new TextEncoder().encode(text.toSave().text).length
  }
  function take(theirs: AgentsMdFile): void {
    file.value = theirs
    if (buffer.value) {
      buffer.value.load(theirs.text)
      return
    }
    const created = kit().createBuffer(theirs.path, theirs.text)
    created.onChanged(() => follow(created))
    follow(created)
    buffer.value = created
  }
  return { file, buffer, isChanged, bytes, take }
}

/** Runs one call at a time and keeps why it failed. Resolves to whether it went well. */
function useAttempt(failure: ShallowRef<CallFailure | null>, isBusy: Ref<boolean>) {
  return async (call: () => Promise<void>): Promise<boolean> => {
    if (isBusy.value) return false
    isBusy.value = true
    try {
      await call()
      failure.value = null
      return true
    } catch (error) {
      failure.value = readCallFailure(error)
      return false
    } finally {
      isBusy.value = false
    }
  }
}

/** Looks at the file again when the user comes back from another program. */
function useReturnToWindow(look: () => void): void {
  window.addEventListener('focus', look)
  onScopeDispose(() => window.removeEventListener('focus', look))
}

/**
 * The AGENTS.md of a host in an editor. A text stays here until the file has it, also when
 * another program changed the file meanwhile.
 *
 * @example const { buffer, save } = useAgentsMdEditor(service, loadKit, host.id)
 */
export function useAgentsMdEditor(
  service: AgentsMdService,
  loadKit: () => Promise<EditorKit>,
  id: HostId,
): AgentsMdEditor {
  let kit: EditorKit
  const { take, ...edited } = useEditedText(() => kit)
  const { file, buffer, isChanged, bytes } = edited
  const failure = shallowRef<CallFailure | null>(null)
  const isBusy = ref(false)
  const attempt = useAttempt(failure, isBusy)
  const isTooLong = computed(() => bytes.value > maxAgentsMdBytes)

  const read = async () => {
    await attempt(async () => {
      const [found, loaded] = await Promise.all([service.read(id), loadKit()])
      kit = loaded
      take(found)
    })
  }

  async function look(): Promise<void> {
    if (!buffer.value || isBusy.value) return
    const theirs = await service.read(id).catch(() => null)
    // One that cannot be read now is told when it is saved.
    if (!theirs || theirs.version === file.value?.version || isBusy.value) return
    if (isChanged.value) failure.value = { code: changedCode, detail: '', params: {} }
    else take(theirs)
  }
  useReturnToWindow(() => void look())
  void read()

  return {
    ...edited,
    isTooLong,
    isBusy,
    failure,
    isConflict: computed(() => failure.value?.code === changedCode),
    read,
    save: async () => {
      if (!buffer.value || isTooLong.value) return false
      const sent = buffer.value.toSave()
      return attempt(async () => {
        file.value = await service.save(id, sent.text, file.value?.version ?? '')
        sent.saved()
      })
    },
    keepMine: async () => {
      await attempt(async () => {
        file.value = await service.read(id)
      })
    },
    loadTheirs: async () => {
      await attempt(async () => take(await service.read(id)))
    },
  }
}
