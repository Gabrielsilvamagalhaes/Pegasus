import { onScopeDispose } from 'vue'
import { isWindowShortcut } from '../../services/shortcuts/defaultShortcuts'
import { useSecretEntryStore } from '../../stores/credentials/useSecretEntryStore'
import { useShortcutStore } from '../../stores/shortcuts/useShortcutStore'
import type { WindowShortcut } from '../../types/shortcuts/shortcut'

/** What each shortcut of the window does. */
export type WindowShortcutRuns = Record<WindowShortcut, () => void>

/**
 * Runs the shortcuts of the window wherever the focus is, and keeps their keys from the
 * terminal. A dialog and a secret being typed go first: then nothing runs.
 *
 * @example useWindowShortcuts({ search: openSearch, settings: openSettings, ...others })
 */
export function useWindowShortcuts(runs: WindowShortcutRuns, target: Window = window): void {
  const entries = useSecretEntryStore()
  const shortcuts = useShortcutStore()
  // Capture: the terminal reads its keys in its own element.
  function onWindowKey(event: KeyboardEvent): void {
    if (shortcuts.isRecording) return
    const action = shortcuts.actionOf(event)
    if (!action || !isWindowShortcut(action)) return
    event.preventDefault()
    event.stopPropagation()
    if (event.repeat || entries.held || document.querySelector('dialog[open]')) return
    runs[action]()
  }
  target.addEventListener('keydown', onWindowKey, true)
  onScopeDispose(() => target.removeEventListener('keydown', onWindowKey, true))
}
