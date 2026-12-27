import type { CredentialQuestionId } from '../../types/credentials/credential'
import type { CredentialService } from './credentialService'

/**
 * Gives up on a question the user walked away from. Nobody waits for the
 * outcome, so a failure is only logged.
 *
 * @example dismissLeftQuestion(service, question.questionId)
 */
export function dismissLeftQuestion(service: CredentialService, id: CredentialQuestionId): void {
  service.dismiss(id).catch((error) => {
    console.info(JSON.stringify({ event: 'credential_dismiss_failed', reason: String(error) }))
  })
}
