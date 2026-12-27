import { onMounted, onUnmounted, type Ref, shallowRef } from 'vue'

/** Keeps those that stayed open in their order and adds the new ones after. */
function inOpeningOrder(known: HTMLDialogElement[]): HTMLDialogElement[] {
  const open = [...document.querySelectorAll<HTMLDialogElement>('dialog[open]')]
  const kept = known.filter((dialog) => open.includes(dialog))
  return [...kept, ...open.filter((dialog) => !kept.includes(dialog))]
}

/**
 * The dialog opened last among those on screen, or null. Every dialog of the app
 * is modal, so this is the only one that takes clicks. It is read from the DOM,
 * so no dialog has to announce itself.
 *
 * @example const dialog = useTopModalDialog()
 */
export function useTopModalDialog(): Readonly<Ref<HTMLDialogElement | null>> {
  const top = shallowRef<HTMLDialogElement | null>(null)
  let known: HTMLDialogElement[] = []
  function look(): void {
    known = inOpeningOrder(known)
    top.value = known.at(-1) ?? null
  }
  const observer = new MutationObserver(look)
  onMounted(() => {
    observer.observe(document.body, { subtree: true, childList: true, attributeFilter: ['open'] })
    look()
  })
  onUnmounted(() => observer.disconnect())
  return top
}
