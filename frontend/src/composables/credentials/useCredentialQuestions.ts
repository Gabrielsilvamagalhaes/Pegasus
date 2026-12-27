import { onScopeDispose } from 'vue'
import type { CredentialService } from '../../services/credentials/credentialService'
import { useCredentialStore } from '../../stores/credentials/useCredentialStore'
import type { CredentialQuestion, CredentialQuestionId } from '../../types/credentials/credential'

/** Whether keys pressed now go to a field or a terminal, whose input is a textarea. */
function isTyping(): boolean {
  return document.activeElement?.matches('input, textarea, select, [contenteditable]') ?? false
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
  const ask = (question: CredentialQuestion) => {
    // Taken before the question covers anything, which moves the focus.
    if (!settled.has(question.questionId)) store.ask({ ...question, takesFocus: !isTyping() })
  }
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
    .then((waiting) => waiting.forEach(ask))
    .catch((error) => {
      console.info(JSON.stringify({ event: 'credential_list_failed', reason: String(error) }))
    })
}
