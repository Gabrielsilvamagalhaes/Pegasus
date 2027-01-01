import type { AutoReconnectStorage } from '../autoReconnectStorage'

/** Keeps the choice in `saved`. */
export class FakeAutoReconnectStorage implements AutoReconnectStorage {
  saved = true

  load(): boolean {
    return this.saved
  }

  save(isOn: boolean): void {
    this.saved = isOn
  }
}
