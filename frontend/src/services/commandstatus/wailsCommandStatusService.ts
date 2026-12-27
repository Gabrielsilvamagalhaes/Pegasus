import type { WaitingCommand } from '../../types/commandstatus/waitingCommand'
import type { CommandStatusService } from './commandStatusService'

/** The functions Wails generates for CommandStatusService in internal/app. */
export interface CommandStatusBindings {
  ListWaitingCommands(): PromiseLike<WaitingCommand[] | null>
}

/** The part of the Wails event API this service uses. */
export interface CommandStatusEventSource {
  On(
    name: 'session:command-waiting',
    listener: (event: { data: WaitingCommand }) => void,
  ): () => void
}

function toWaitingCommand({ sessionId, waiting }: WaitingCommand): WaitingCommand {
  return { sessionId, waiting }
}

/**
 * Creates the CommandStatusService that talks to the Go backend.
 *
 * @example createWailsCommandStatusService(commandStatusBindings, Events)
 */
export function createWailsCommandStatusService(
  bindings: CommandStatusBindings,
  events: CommandStatusEventSource,
): CommandStatusService {
  return {
    listWaiting: async () => ((await bindings.ListWaitingCommands()) ?? []).map(toWaitingCommand),
    onChanged: (listener) =>
      events.On('session:command-waiting', ({ data }) => listener(toWaitingCommand(data))),
  }
}
