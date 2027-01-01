import { onBeforeUnmount, onMounted, type Ref, ref, watch } from 'vue'
import { isFieldInUse, isTerminalFocused } from '../../services/credentials/fieldInUse'
import { watchUserGestures } from '../../services/tabs/userGestures'
import type { WaitingState } from '../../types/lasttabs/waitingState'

/** Whether the user is at the question of a waiting tab. */
export interface PaneAttention {
  /** False once they went elsewhere, in this window or to another tab. */
  isAttended: Readonly<Ref<boolean>>
  /** Whether they wait for the question that appears now, having done nothing since. */
  isStillAwaited(): boolean
}

/** Starts again with each connection, and with each look at the tab. */
function useUntouchedSince(state: Readonly<Ref<WaitingState>>): () => boolean {
  let untouched = watchUserGestures(window)
  function restart(): void {
    untouched()
    untouched = watchUserGestures(window)
  }
  watch(state, (now) => now === 'connecting' && restart(), { flush: 'sync' })
  onBeforeUnmount(() => untouched())
  return () => {
    const isUntouched = untouched()
    untouched = watchUserGestures(window)
    return isUntouched
  }
}

/**
 * Follows whether the question in a pane has the keyboard. It is the user who goes to it,
 * by the tab or by a click: then the field takes the focus from a terminal beside it.
 *
 * @example const { isAttended } = usePaneAttention(pane, () => props.focused, state)
 */
export function usePaneAttention(
  pane: Readonly<Ref<HTMLElement | null>>,
  isFocused: () => boolean,
  state: Readonly<Ref<WaitingState>>,
): PaneAttention {
  const isAttended = ref(isFocused())
  const isUntouched = useUntouchedSince(state)
  const isInside = ({ target }: Event) => target instanceof Node && !!pane.value?.contains(target)
  function focusField(): void {
    if (isFieldInUse() && !isTerminalFocused()) return
    pane.value?.querySelector<HTMLElement>('input')?.focus()
  }
  function onPointerDown(event: Event): void {
    isAttended.value = isInside(event)
  }
  // Not on the press: that one would take the focus away again.
  function onClick(event: Event): void {
    if (isInside(event) && !pane.value?.contains(document.activeElement)) focusField()
  }
  watch(isFocused, (now) => {
    isAttended.value = now
  })
  watch(isAttended, (now) => now && focusField(), { flush: 'post' })
  onMounted(() => {
    window.addEventListener('pointerdown', onPointerDown, true)
    window.addEventListener('click', onClick)
  })
  onBeforeUnmount(() => {
    window.removeEventListener('pointerdown', onPointerDown, true)
    window.removeEventListener('click', onClick)
  })
  return { isAttended, isStillAwaited: () => isAttended.value && isUntouched() }
}
