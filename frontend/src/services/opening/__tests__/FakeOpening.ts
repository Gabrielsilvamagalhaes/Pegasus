import type { OpeningStorage } from '../openingStorage'
import type { WindowOpening } from '../windowOpening'

/** Keeps the choice in `isOn`. */
export class FakeOpeningStorage implements OpeningStorage {
  isOn = true

  load(): boolean {
    return this.isOn
  }

  save(isOn: boolean): void {
    this.isOn = isOn
  }
}

/** Tells in `state` how far it is. */
export class FakeWindowOpening implements WindowOpening {
  state: 'loading' | 'playing' | 'open' = 'loading'

  async play(): Promise<void> {
    if (this.state === 'loading') this.state = 'playing'
  }

  end(): void {
    this.state = 'open'
  }
}

/** Storage of the webview, in `saved`. */
export class FakeWebStorage {
  readonly saved = new Map<string, string>()

  getItem(key: string): string | null {
    return this.saved.get(key) ?? null
  }

  setItem(key: string, value: string): void {
    this.saved.set(key, value)
  }
}
