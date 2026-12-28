import { onScopeDispose, type Ref, ref, type ShallowRef, shallowRef, watch } from 'vue'
import type { ShareService } from '../../services/share/shareService'
import type { AttachQuestion } from '../../types/share/share'
import type { TerminalSessionId } from '../../types/terminal/terminal'

/** A command can start or end in any of the tabs while the user decides. */
const lookAgainMilliseconds = 2000

/** The request of an agent for a tab, and which one it gets. */
export interface AttachChoice {
  /** Null until the backend told who asks and for what. */
  question: Readonly<ShallowRef<AttachQuestion | null>>
  /**
   * The tab the user sees selected, empty until they chose among several. No backend
   * keeps it: the approval names it.
   */
  picked: Ref<TerminalSessionId>
}

/**
 * Follows the request of an agent that is shown in the tab `anchor`, and holds the
 * choice of the user.
 *
 * @example const { question, picked } = useAttachQuestion(service, props.request.sessionId, () => props.shown)
 */
export function useAttachQuestion(
  service: ShareService,
  anchor: TerminalSessionId,
  isShown: () => boolean,
): AttachChoice {
  const question = shallowRef<AttachQuestion | null>(null)
  const picked = ref<TerminalSessionId>('')
  let latest = 0
  async function look(): Promise<void> {
    const asked = ++latest
    try {
      const found = await service.offeredTabs(anchor)
      if (asked !== latest) return
      const [only, ...others] = found.tabs
      if (!question.value && only && !others.length) picked.value = only.id
      question.value = found
    } catch (error) {
      console.info(JSON.stringify({ event: 'attach_question_failed', reason: String(error) }))
    }
  }
  let timer: ReturnType<typeof setTimeout> | undefined
  /** Starts over with each look, so there is at most one to wait for. */
  function lookFromNowOn(): void {
    clearTimeout(timer)
    timer = setTimeout(lookFromNowOn, lookAgainMilliseconds)
    if (isShown() || !question.value) void look()
  }
  lookFromNowOn()
  watch(isShown, lookFromNowOn)
  onScopeDispose(() => clearTimeout(timer))
  return { question, picked }
}
