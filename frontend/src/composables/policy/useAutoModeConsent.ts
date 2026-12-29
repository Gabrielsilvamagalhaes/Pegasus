import { computed, type Ref, ref, type WritableComputedRef } from 'vue'
import type { PolicyLevel } from '../../types/policy/hostPolicy'

/** The choice of a level, with a question before auto mode. */
export interface AutoModeConsent {
  /** What the choice shows. Picking auto mode here asks first. */
  picked: WritableComputedRef<PolicyLevel>
  /** Whether the question is on screen. Setting it to false refuses. */
  isAsking: Ref<boolean>
  /** Takes auto mode, as the answer to the question. */
  accept(): void
}

/**
 * Keeps auto mode out of `level` until the user accepted its risks, so that nothing can
 * save it before. Every other level is taken at once.
 *
 * @example const { picked, isAsking, accept } = useAutoModeConsent(level)
 */
export function useAutoModeConsent(level: Ref<PolicyLevel>): AutoModeConsent {
  const isAsking = ref(false)
  const picked = computed<PolicyLevel>({
    // The radio button follows the click, and goes back when the user refuses.
    get: () => (isAsking.value ? 'automatic' : level.value),
    set: (choice) => {
      isAsking.value = choice === 'automatic' && level.value !== 'automatic'
      if (!isAsking.value) level.value = choice
    },
  })
  function accept(): void {
    if (!isAsking.value) return
    level.value = 'automatic'
    isAsking.value = false
  }
  return { picked, isAsking, accept }
}
