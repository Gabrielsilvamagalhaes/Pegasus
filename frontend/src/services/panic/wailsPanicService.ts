import type { PanicStatus } from '../../types/panic/panic'
import type { PanicService } from './panicService'

/** The functions Wails generates for PanicService in internal/app. */
export interface PanicBindings {
  PanicStatus(): PromiseLike<PanicStatus>
  BlockAgent(): PromiseLike<void>
  UnblockAgent(): PromiseLike<void>
  InterruptAgentSessions(): PromiseLike<number>
}

/** The part of the Wails event API this service uses. */
export interface PanicEventSource {
  On(name: 'panic:changed' | 'tray:allow-wanted', listener: () => void): () => void
}

/**
 * Creates the PanicService that talks to the Go backend.
 *
 * @example createWailsPanicService(panicBindings, Events)
 */
export function createWailsPanicService(
  bindings: PanicBindings,
  events: PanicEventSource,
): PanicService {
  return {
    status: async () => bindings.PanicStatus(),
    block: async () => bindings.BlockAgent(),
    unblock: async () => bindings.UnblockAgent(),
    interruptAgentSessions: async () => bindings.InterruptAgentSessions(),
    onChanged: (listener) => events.On('panic:changed', () => listener()),
    onAllowWanted: (listener) => events.On('tray:allow-wanted', () => listener()),
  }
}
