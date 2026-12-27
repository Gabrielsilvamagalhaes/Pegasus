import type { TerminalControl } from '../../types/takeover/terminalControl'
import type { TakeoverService } from './takeoverService'

/** Who controls a terminal, as the backend sends it: session.ControlState in Go. */
export type BackendControl = Omit<TerminalControl, 'controller'> & { controller: string }

/** The functions Wails generates for ControlService in internal/app. */
export interface TakeoverBindings {
  ListControls(): PromiseLike<BackendControl[] | null>
  HandBackControl(id: string): PromiseLike<void>
}

/** The part of the Wails event API this service uses. */
export interface TakeoverEventSource {
  On(
    name: 'session:control-changed',
    listener: (event: { data: BackendControl }) => void,
  ): () => void
}

function toControl(sent: BackendControl): TerminalControl {
  return { ...sent, controller: sent.controller === 'agent' ? 'agent' : 'user' }
}

/**
 * Creates the TakeoverService that talks to the Go backend.
 *
 * @example createWailsTakeoverService(controlBindings, Events)
 */
export function createWailsTakeoverService(
  bindings: TakeoverBindings,
  events: TakeoverEventSource,
): TakeoverService {
  return {
    listControls: async () => ((await bindings.ListControls()) ?? []).map(toControl),
    onChanged: (listener) =>
      events.On('session:control-changed', ({ data }) => listener(toControl(data))),
    handBack: async (id) => bindings.HandBackControl(id),
  }
}
