import type { WindowFrame } from '../windowFrame'

/** Remembers what was asked of the window. */
export class FakeWindowFrame implements WindowFrame {
  asked: string[] = []
  maximised = false
  private readonly listeners = new Set<(isMaximised: boolean) => void>()

  async minimise(): Promise<void> {
    this.asked.push('minimise')
  }

  async toggleMaximise(): Promise<void> {
    this.maximised = !this.maximised
    for (const listener of this.listeners) listener(this.maximised)
  }

  async close(): Promise<void> {
    this.asked.push('close')
  }

  async isMaximised(): Promise<boolean> {
    return this.maximised
  }

  onMaximisedChange(listener: (isMaximised: boolean) => void): () => void {
    this.listeners.add(listener)
    return () => this.listeners.delete(listener)
  }
}
