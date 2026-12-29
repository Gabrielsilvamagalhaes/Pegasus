import { type ComputedRef, computed, onScopeDispose, type Ref, ref, shallowRef } from 'vue'
import type { ChatService } from '../../services/chat/chatService'
import type { ClaudeSignIn } from '../../types/chat/chat'
import type { ClaudeCodeRegistration } from '../../types/claudecode/claudeCode'
import type { ClaudeCodeRegistrationState } from '../claudecode/useClaudeCodeRegistration'

/** What stands between the user and their first message. */
export type ChatStage =
  | 'looking'
  | 'cli_missing'
  | 'relay_missing'
  | 'not_connected'
  | 'connecting'
  | 'signed_out'
  | 'ready'

export interface ChatReadiness {
  stage: ComputedRef<ChatStage>
  isChecking: Readonly<Ref<boolean>>
  /** Looks again, for a user who did something about it elsewhere. */
  check(): Promise<void>
}

/** What the user goes to another window for. Coming back is worth another look. */
const solvedElsewhere: readonly ChatStage[] = ['cli_missing', 'relay_missing', 'signed_out']

/**
 * The chat brings its own configuration, so another registration under the name of
 * Pegasus is not in its way. Only one that is missing is asked for.
 */
function stageOf(found: ClaudeCodeRegistration, isBusy: boolean, signIn: ClaudeSignIn): ChatStage {
  if (!found.cliFound) return 'cli_missing'
  if (!found.relayPath) return 'relay_missing'
  if (found.state === 'not_registered') return isBusy ? 'connecting' : 'not_connected'
  return signIn === 'signed_out' ? 'signed_out' : 'ready'
}

/**
 * Tells whether the chat can begin, and looks again when the user comes back to the
 * window. What cannot be read is no obstacle: sending then says what is wrong.
 *
 * @example const { stage, check } = useChatReadiness(claudeCode, service)
 */
export function useChatReadiness(
  claudeCode: Pick<ClaudeCodeRegistrationState, 'registration' | 'busy' | 'refresh'>,
  service: ChatService,
  target: Window = window,
): ChatReadiness {
  const signIn = shallowRef<ClaudeSignIn>('unknown')
  const isChecking = ref(false)
  const stage = computed(() => {
    const found = claudeCode.registration.value
    if (found) return stageOf(found, claudeCode.busy.value, signIn.value)
    return claudeCode.busy.value ? 'looking' : 'ready'
  })

  async function readSignIn(): Promise<void> {
    signIn.value = await service.signIn().catch((): ClaudeSignIn => 'unknown')
  }
  async function check(): Promise<void> {
    if (isChecking.value) return
    isChecking.value = true
    await Promise.all([claudeCode.refresh(), readSignIn()])
    isChecking.value = false
  }
  const onWindowFocus = () => {
    if (solvedElsewhere.includes(stage.value)) void check()
  }

  target.addEventListener('focus', onWindowFocus)
  onScopeDispose(() => target.removeEventListener('focus', onWindowFocus))
  void readSignIn()
  return { stage, isChecking, check }
}
