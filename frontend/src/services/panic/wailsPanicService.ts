import type { PanicStatus } from '../../types/panic/panic'
import type { PanicService } from './panicService'

/** The functions Wails generates for PanicService in internal/app. */
export interface PanicBindings {
  PanicStatus(): PromiseLike<PanicStatus>
  BlockAgent(): PromiseLike<void>
  UnblockAgent(): PromiseLike<void>
  InterruptAgentSessions(): PromiseLike<number>
}

/**
 * Creates the PanicService that talks to the Go backend.
 *
 * @example createWailsPanicService(panicBindings)
 */
export function createWailsPanicService(bindings: PanicBindings): PanicService {
  return {
    status: async () => bindings.PanicStatus(),
    block: async () => bindings.BlockAgent(),
    unblock: async () => bindings.UnblockAgent(),
    interruptAgentSessions: async () => bindings.InterruptAgentSessions(),
  }
}
