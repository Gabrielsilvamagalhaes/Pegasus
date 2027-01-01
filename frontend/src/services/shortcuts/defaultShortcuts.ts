import {
  type ShortcutAction,
  type ShortcutBindings,
  shortcutGroups,
  type WindowShortcut,
} from '../../types/shortcuts/shortcut'

/** The shortcuts of someone who never changed them. */
export const defaultShortcuts: ShortcutBindings = {
  search: ['Ctrl+Shift+P'],
  settings: ['Ctrl+,'],
  sidebar: ['Ctrl+Shift+B'],
  chat: [],
  docker: [],
  services: [],
  dictate: ['Ctrl+Shift+M'],
  newConnection: ['Ctrl+Shift+T'],
  closeTab: ['Ctrl+Shift+W'],
  nextTab: ['Ctrl+PageDown'],
  previousTab: ['Ctrl+PageUp'],
  moveTabUp: ['Ctrl+Shift+PageUp'],
  moveTabDown: ['Ctrl+Shift+PageDown'],
  renameTab: ['Ctrl+Shift+R'],
  splitRight: ['Ctrl+Shift+D'],
  enlarge: ['Ctrl+Shift+Enter'],
  paneLeft: ['Ctrl+Shift+Left'],
  paneRight: ['Ctrl+Shift+Right'],
  paneUp: ['Ctrl+Shift+Up'],
  paneDown: ['Ctrl+Shift+Down'],
  copy: ['Ctrl+Shift+C', 'Ctrl+Insert'],
  paste: ['Ctrl+Shift+V', 'Shift+Insert'],
  takeSuggestion: ['Right', 'Tab'],
  fontLarger: ['Ctrl+=', 'Ctrl++'],
  fontSmaller: ['Ctrl+-'],
  fontReset: ['Ctrl+0'],
  saveFile: ['Ctrl+S'],
}

/** Every action, in the order the settings list it. */
export const shortcutActions: readonly ShortcutAction[] = shortcutGroups.flatMap(
  ({ actions }) => actions,
)

/**
 * Whether an action works wherever the focus is.
 *
 * @example isWindowShortcut('search') // true
 */
export function isWindowShortcut(action: ShortcutAction): action is WindowShortcut {
  return shortcutGroups.some(
    ({ id, actions }) =>
      (id === 'window' || id === 'tabs' || id === 'split') &&
      (actions as readonly ShortcutAction[]).includes(action),
  )
}
