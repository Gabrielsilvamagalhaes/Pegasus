import { onScopeDispose } from 'vue'
import { watchUserGestures } from '../../services/tabs/userGestures'
import { useCredentialStore } from '../../stores/credentials/useCredentialStore'
import { useHostStore } from '../../stores/hosts/useHostStore'
import type { OpenCredentialQuestion } from '../../types/credentials/credential'
import type { HostId } from '../../types/hosts/host'

/** The host the user picked last, and whether they did nothing since. */
interface HostRequest {
  hostId: HostId
  untouched(): boolean
}

/** Follows the clicks on hosts. `finish` ends the wait and says if it still stood. */
function useHostRequest(): { hostId(): HostId | null; finish(): boolean } {
  let request: HostRequest | null = null
  function finish(): boolean {
    const isUntouched = request?.untouched() ?? false
    request = null
    return isUntouched
  }
  useHostStore().$onAction(({ name, args, after }) => {
    if (name !== 'requestConnect') return
    after(() => {
      finish()
      request = { hostId: args[0].id, untouched: watchUserGestures(window) }
    })
  })
  onScopeDispose(finish)
  return { hostId: () => request?.hostId ?? null, finish }
}

/**
 * Tells whether a question that appears now is the one the user is waiting for:
 * they just asked for that host, did nothing since, and nothing else is asked.
 * Only that one may open with the focus. The agent chooses when its questions
 * appear, so they never do (issue #5). Each request counts for one question.
 *
 * @example const isAwaited = useAwaitedQuestion(); if (isAwaited(question)) input.focus()
 */
export function useAwaitedQuestion(): (question: OpenCredentialQuestion) => boolean {
  const store = useCredentialStore()
  const request = useHostRequest()
  return ({ opener, hostId }) => {
    if (opener !== 'user' || request.hostId() !== hostId) return false
    const isAlone = store.questions.filter((question) => !question.left).length === 1
    return request.finish() && isAlone
  }
}
