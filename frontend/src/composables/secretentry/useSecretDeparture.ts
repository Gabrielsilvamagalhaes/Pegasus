import { onBeforeUnmount, onMounted, type Ref } from 'vue'
import { type SecretEntry, useSecretEntryStore } from '../../stores/credentials/useSecretEntryStore'

/** What the owner of a secret field knows of the user's decision. */
export interface SecretDeparture {
  /** The user decided. Resolves to false when that came to nothing. */
  decide(outcome: Promise<boolean>): void
  /** The user is typing again, so what they decided no longer counts. */
  undecide(): void
}

/**
 * Says whether a click outside `scope` is still being handled. Events of the
 * backend arrive in tasks of their own, so what leaves meanwhile leaves by it.
 */
function useOngoingClick(scope: Readonly<Ref<HTMLElement | null>>): () => boolean {
  let ongoing = false
  let timer: ReturnType<typeof setTimeout> | undefined
  function onWindowClick({ target }: Event): void {
    if (target instanceof Node && scope.value?.contains(target)) return
    ongoing = true
    clearTimeout(timer)
    timer = setTimeout(() => {
      ongoing = false
    })
  }
  onMounted(() => window.addEventListener('click', onWindowClick, true))
  onBeforeUnmount(() => window.removeEventListener('click', onWindowClick, true))
  return () => ongoing
}

function useDecision(): SecretDeparture & { current(): Promise<boolean> | null } {
  let decision: Promise<boolean> | null = null
  const undecide = () => {
    decision = null
  }
  return {
    current: () => decision,
    undecide,
    decide: (outcome) => {
      decision = outcome
      void outcome.then((stands) => {
        if (!stands && decision === outcome) undecide()
      })
    },
  }
}

/**
 * Closes the keyboard when a secret field leaves the screen, unless the user
 * made it leave: that is the default, so nobody has to remember to ask for it.
 * A field nobody could see, because another layer covers it, just goes.
 *
 * @example const { decide } = useSecretDeparture(form, () => entry); decide(answer(secret))
 */
export function useSecretDeparture(
  scope: Readonly<Ref<HTMLElement | null>>,
  entry: () => SecretEntry,
): SecretDeparture {
  const entries = useSecretEntryStore()
  const isClicking = useOngoingClick(scope)
  const { current, decide, undecide } = useDecision()
  const isHidden = () => entries.interrupted !== null || !!scope.value?.closest('[inert]')
  onBeforeUnmount(async () => {
    const left = entry()
    // Without a decision nothing is awaited: the next question must not appear.
    const isDecided = isHidden() || isClicking() || (current() !== null && (await current()))
    if (isDecided) entries.close(left.id)
    else entries.interrupt(left)
  })
  return { decide, undecide }
}
