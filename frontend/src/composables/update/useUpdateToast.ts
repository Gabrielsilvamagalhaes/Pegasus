import { type ComputedRef, computed, type Ref, ref } from 'vue'
import { type UpdateToastKind, updateToastOf } from './updateToast'
import type { Update } from './useUpdate'

/** What the toast shows, and how the user is rid of it until Pegasus opens again. */
export interface UpdateToastControl {
  /** Null while there is nothing to show. */
  kind: ComputedRef<UpdateToastKind | null>
  /** Whether the user hid the offer of a new version. */
  isOfferPutOff: Ref<boolean>
  putOff(): void
}

/**
 * Follows `update` for the toast. What an update brought and the offer of the next one are
 * put off apart. `isReading` tells whether the dialog is open: it says the same, and the
 * window under it cannot be used.
 *
 * @example const { kind, putOff } = useUpdateToast(update, isReading)
 */
export function useUpdateToast(update: Update, isReading: Ref<boolean>): UpdateToastControl {
  const isOfferPutOff = ref(false)
  const isNewsPutOff = ref(false)
  const wanted = computed(() => {
    const state = update.state.value
    return state && updateToastOf(state, update.failure.value ?? state.failure)
  })
  const isPutOff = computed(() =>
    wanted.value === 'updated' ? isNewsPutOff.value : isOfferPutOff.value,
  )
  return {
    kind: computed(() => (isReading.value || isPutOff.value ? null : wanted.value)),
    isOfferPutOff,
    putOff: () => {
      if (wanted.value === 'updated') isNewsPutOff.value = true
      else isOfferPutOff.value = true
    },
  }
}
