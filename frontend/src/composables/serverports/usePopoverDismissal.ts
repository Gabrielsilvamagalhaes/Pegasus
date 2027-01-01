import { onMounted, onScopeDispose, type Ref } from 'vue'

/**
 * Closes a popover on a press outside `root`, which holds the popover and its button.
 * Call it from the popover.
 *
 * @example usePopoverDismissal(root, () => emit('close'))
 */
export function usePopoverDismissal(
  root: Readonly<Ref<HTMLElement | null>>,
  close: () => void,
): void {
  const onPress = (event: PointerEvent) => {
    const around = root.value
    if (around && event.target instanceof Node && !around.contains(event.target)) close()
  }
  // Captured: the terminal keeps some presses to itself.
  onMounted(() => document.addEventListener('pointerdown', onPress, true))
  onScopeDispose(() => document.removeEventListener('pointerdown', onPress, true))
}
