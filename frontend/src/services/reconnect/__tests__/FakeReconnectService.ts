import { reactive } from 'vue'
import type { TerminalSessionId } from '../../../types/terminal/terminal'
import type { ReconnectService } from '../reconnectService'

/** A test adds to `unanswered` the sessions whose server went silent. */
export class FakeReconnectService implements ReconnectService {
  readonly unanswered = reactive(new Set<TerminalSessionId>())

  wasUnanswered(id: TerminalSessionId): boolean {
    return this.unanswered.has(id)
  }
}
