import type { HostIcon, ListedHostIcon } from '../../../types/hosticons/hostIcon'
import { automaticIcon } from '../../../types/hosticons/hostIcon'
import type { HostId } from '../../../types/hosts/host'
import type { HostIconService } from '../hostIconService'

/** Keeps the icons in memory. Set `error` to make every call reject with it. */
export class FakeHostIconService implements HostIconService {
  error: Error | null = null
  /** What the user chooses in the dialog. */
  chosen = ''
  readonly icons = new Map<HostId, HostIcon>()
  readonly systems = new Map<HostId, string>()
  private readonly listeners = new Set<() => void>()

  async list(): Promise<ListedHostIcon[]> {
    if (this.error) throw this.error
    return [...new Set([...this.icons.keys(), ...this.systems.keys()])].map((hostId) => ({
      hostId,
      icon: this.icons.get(hostId) ?? automaticIcon,
      system: this.systems.get(hostId) ?? '',
    }))
  }

  async save(id: HostId, icon: HostIcon): Promise<void> {
    if (this.error) throw this.error
    this.icons.set(id, icon)
  }

  async chooseImage(): Promise<string> {
    if (this.error) throw this.error
    return this.chosen
  }

  onChanged(listener: () => void): () => void {
    this.listeners.add(listener)
    return () => this.listeners.delete(listener)
  }

  /** The server of a host says what it runs. */
  say(id: HostId, system: string): void {
    this.systems.set(id, system)
    for (const listener of this.listeners) listener()
  }
}
