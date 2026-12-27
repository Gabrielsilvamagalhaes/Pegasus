import { type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { CredentialService } from '../../services/credentials/credentialService'
import { useCredentialStore } from '../../stores/credentials/useCredentialStore'
import type { CredentialQuestion } from '../../types/credentials/credential'

/** What the user can do with a question. */
export interface CredentialAnswer {
  answering: Ref<boolean>
  failure: ShallowRef<CallFailure | null>
  /** The secret goes straight to the service and is not kept. */
  answer(secret: string, save: boolean): Promise<void>
  dismiss(): Promise<void>
}

/** Runs one call at a time and keeps why the last one failed. */
function useSettlingCall(onSettled: () => void) {
  const answering = ref(false)
  const failure = shallowRef<CallFailure | null>(null)
  async function settleWith(call: () => Promise<void>): Promise<void> {
    if (answering.value) return
    answering.value = true
    failure.value = null
    try {
      await call()
      onSettled()
    } catch (error) {
      failure.value = readCallFailure(error)
    } finally {
      answering.value = false
    }
  }
  return { answering, failure, settleWith }
}

/**
 * Answers one question. The question leaves the screen once the backend has
 * the answer, and stays with a failure otherwise.
 *
 * @example const { answer, dismiss } = useCredentialAnswer(service, question)
 */
export function useCredentialAnswer(
  service: CredentialService,
  { questionId, hostId }: CredentialQuestion,
): CredentialAnswer {
  const store = useCredentialStore()
  const { answering, failure, settleWith } = useSettlingCall(() => store.settle(questionId))
  return {
    answering,
    failure,
    answer: (secret, save) => {
      store.noteAnswer(hostId)
      return settleWith(() => service.answer(questionId, secret, save))
    },
    dismiss: () => settleWith(() => service.dismiss(questionId)),
  }
}
