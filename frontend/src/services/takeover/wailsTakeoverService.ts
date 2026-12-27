import type { HandBackBlock, TerminalControl } from '../../types/takeover/terminalControl'
import type { TakeoverService } from './takeoverService'

/** Who controls a terminal, as the backend sends it: session.ControlState in Go. */
export type BackendControl = Omit<TerminalControl, 'controller' | 'blocked'> & {
  controller: string
  blocked: string
}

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

const blocks: readonly string[] = [
  '',
  'command_running',
  'other_prompt',
  'line_waiting',
  'prompt_outdated',
] satisfies HandBackBlock[]

function toBlock(sent: string): HandBackBlock {
  return blocks.includes(sent) ? (sent as HandBackBlock) : 'prompt_unknown'
}

function toControl(sent: BackendControl): TerminalControl {
  const controller = sent.controller === 'agent' ? 'agent' : 'user'
  return { ...sent, controller, blocked: toBlock(sent.blocked) }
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
