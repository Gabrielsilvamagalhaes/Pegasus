import { onScopeDispose } from 'vue'
import type { CredentialService } from '../../services/credentials/credentialService'
import { dismissLeftQuestion } from '../../services/credentials/dismissLeftQuestion'
import { useCredentialStore } from '../../stores/credentials/useCredentialStore'
import type { CredentialQuestion, CredentialQuestionId } from '../../types/credentials/credential'

/** Puts questions in the store, or gives up on those of a host the user left. */
function useQuestionAsker(service: CredentialService): (question: CredentialQuestion) => void {
  const store = useCredentialStore()
  return (question) => {
    const isLeft = question.opener === 'user' && store.hasLeft(question.hostId)
    if (isLeft && !question.tabId) {
      dismissLeftQuestion(service, question.questionId)
      return
    }
    store.ask(question)
  }
}

/**
 * Keeps the credential store in step with what the backend asks, including
 * questions of connections the screen did not start.
 *
 * @example useCredentialQuestions(injectRequired(credentialServiceKey))
 */
export function useCredentialQuestions(service: CredentialService): void {
  const store = useCredentialStore()
  const settled = new Set<CredentialQuestionId>()
  const ask = useQuestionAsker(service)
  onScopeDispose(service.onAsked(ask))
  onScopeDispose(service.onNotSaved(store.reportNotSaved))
  onScopeDispose(
    service.onSettled((id) => {
      settled.add(id)
      store.settle(id)
    }),
  )
  service
    .listQuestions()
    .then((waiting) => waiting.filter(({ questionId }) => !settled.has(questionId)).forEach(ask))
    .catch((error) => {
      console.info(JSON.stringify({ event: 'credential_list_failed', reason: String(error) }))
    })
}
