import { onScopeDispose } from 'vue'
import { useSecretEntryStore } from '../../stores/credentials/useSecretEntryStore'

function isSearchKey({ key, ctrlKey, shiftKey, altKey, metaKey }: KeyboardEvent): boolean {
  return ctrlKey && shiftKey && !altKey && !metaKey && key.toLowerCase() === 'p'
}

/**
 * Calls `open` on Ctrl+Shift+P, wherever the focus is, and keeps the key from the
 * terminal. Another dialog and a secret being typed go first: then nothing opens.
 *
 * @example useSearchShortcut(() => { isOpen.value = true })
 */
export function useSearchShortcut(open: () => void, target: Window = window): void {
  const entries = useSecretEntryStore()
  // Capture: the terminal reads its keys in its own element.
  function onSearchKey(event: KeyboardEvent): void {
    if (!isSearchKey(event)) return
    event.preventDefault()
    event.stopPropagation()
    if (!entries.held && !document.querySelector('dialog[open]')) open()
  }
  target.addEventListener('keydown', onSearchKey, true)
  onScopeDispose(() => target.removeEventListener('keydown', onSearchKey, true))
}
