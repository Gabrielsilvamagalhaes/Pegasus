import type { Unsubscribe } from '../../terminal/terminalService'
import type { CloseRequestListener, WindowCloseService } from '../windowCloseService'

/** Lets a test play the closing window with `requestClose`. */
export class FakeWindowCloseService implements WindowCloseService {
  confirmed = 0
  unsavedFiles = 0
  unappliedChanges = 0
  workingAgents: readonly number[] = []
  isSeveral = true
  private listeners = new Set<CloseRequestListener>()

  onCloseRequested(listener: CloseRequestListener): Unsubscribe {
    this.listeners.add(listener)
    return () => this.listeners.delete(listener)
  }

  async confirmClose(): Promise<void> {
    this.confirmed++
  }

  async noteUnsavedFiles(count: number): Promise<void> {
    this.unsavedFiles = count
  }

  async noteUnappliedChanges(count: number): Promise<void> {
    this.unappliedChanges = count
  }

  requestClose(activeSessions: number): void {
    const { unsavedFiles, unappliedChanges, workingAgents, isSeveral } = this
    for (const listener of this.listeners) {
      listener({ activeSessions, unsavedFiles, unappliedChanges, workingAgents, isSeveral })
    }
  }
}
