import type { ShortcutBindings } from '../../../types/shortcuts/shortcut'
import type { ShortcutStorage } from '../shortcutStorage'

/** Keeps the changed shortcuts in `saved`. */
export class FakeShortcutStorage implements ShortcutStorage {
  constructor(public saved: Partial<ShortcutBindings> = {}) {}

  load(): Partial<ShortcutBindings> {
    return this.saved
  }

  save(changed: Partial<ShortcutBindings>): void {
    this.saved = changed
  }
}
