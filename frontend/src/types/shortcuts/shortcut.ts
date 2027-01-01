/** What a shortcut can do, in the order the settings list it. */
export const shortcutGroups = [
  {
    id: 'window',
    actions: ['search', 'settings', 'sidebar', 'chat', 'docker', 'services', 'dictate'],
  },
  {
    id: 'tabs',
    actions: [
      'newConnection',
      'closeTab',
      'nextTab',
      'previousTab',
      'moveTabUp',
      'moveTabDown',
      'renameTab',
    ],
  },
  {
    id: 'split',
    actions: ['splitRight', 'enlarge', 'paneLeft', 'paneRight', 'paneUp', 'paneDown'],
  },
  {
    id: 'terminal',
    actions: ['copy', 'paste', 'takeSuggestion', 'fontLarger', 'fontSmaller', 'fontReset'],
  },
  { id: 'files', actions: ['saveFile'] },
] as const

type ShortcutGroup = (typeof shortcutGroups)[number]

/** Something that keys can ask for. */
export type ShortcutAction = ShortcutGroup['actions'][number]

/** What works wherever the focus is. */
export type WindowShortcut = Extract<
  ShortcutGroup,
  { id: 'window' | 'tabs' | 'split' }
>['actions'][number]

/** What the keys do with terminals side by side. */
export type SplitShortcut = Extract<ShortcutGroup, { id: 'split' }>['actions'][number]

/** Keys pressed together, written as `Ctrl+Shift+P`: Ctrl, Alt and Shift in this order. */
export type KeyCombination = string

/** The combinations of each action. An action can have none. */
export type ShortcutBindings = Record<ShortcutAction, readonly KeyCombination[]>

/** One place among the combinations of an action. The one after the last is a new one. */
export interface ShortcutSlot {
  action: ShortcutAction
  index: number
}
