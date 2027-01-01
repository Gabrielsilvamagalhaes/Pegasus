import type { CommandMark } from '../../types/terminal/commandMark'
import type {
  LiveSession,
  PasswordLogin,
  TabProgram,
  TerminalEndReason,
  TerminalSize,
} from '../../types/terminal/terminal'
import { decodeBase64, encodeBase64 } from './base64'
import type { TerminalService } from './terminalService'

/** A registered session as the backend sends it: session.Entry in Go. */
export type BackendSession = Omit<LiveSession, 'opener' | 'program' | 'replaces'> & {
  opener: string
  /** With an empty kind for a login shell. */
  program: { kind: string; name: string }
  replaces?: string
}

/** A mark as the backend sends it: session.Mark in Go. */
export interface BackendMark {
  offset: number
  kind: string
  exitCode: number
  hasExitCode: boolean
  directory: string
  mayHaveInput?: boolean
}

/** The functions Wails generates for TerminalService in internal/app. */
export interface TerminalBindings {
  OpenWithPassword(login: PasswordLogin): PromiseLike<string>
  Write(id: string, typed: string): PromiseLike<void>
  Resize(id: string, size: TerminalSize): PromiseLike<void>
  GrantOutputCredit(id: string, bytes: number): PromiseLike<void>
  Close(id: string): PromiseLike<void>
  ListSessions(): PromiseLike<BackendSession[] | null>
}

/** Payloads of the events internal/app emits, by event name. */
export interface TerminalEventPayloads {
  'terminal:output': {
    sessionId: string
    chunk: string | null
    marks?: readonly BackendMark[] | null
  }
  'terminal:ended': { sessionId: string; reason: string }
  'session:opened': BackendSession
}

/** The part of the Wails event API this service uses. */
export interface TerminalEventSource {
  On<Name extends keyof TerminalEventPayloads>(
    name: Name,
    listener: (event: { data: TerminalEventPayloads[Name] }) => void,
  ): () => void
}

const programKinds: readonly TabProgram['kind'][] = ['docker-shell', 'docker-logs', 'service-logs']

function toTabProgram({ kind: sent, name }: BackendSession['program']): TabProgram | undefined {
  const kind = programKinds.find((known) => known === sent)
  return kind && { kind, name }
}

function toLiveSession({ program, ...sent }: BackendSession): LiveSession {
  const session: LiveSession = { ...sent, opener: sent.opener === 'agent' ? 'agent' : 'user' }
  const runs = toTabProgram(program)
  return runs ? { ...session, program: runs } : session
}

/** Leaves out a mark it does not know: the output it came with must get through. */
function toCommandMark(sent: BackendMark): CommandMark | null {
  const { offset, kind, directory } = sent
  const exitCode = sent.hasExitCode ? sent.exitCode : null
  switch (kind) {
    case 'prompt':
      return { offset, kind, exitCode, directory, mayHaveInput: sent.mayHaveInput ?? false }
    case 'command_ended':
      return { offset, kind, exitCode }
    case 'line_started':
    case 'command_started':
      return { offset, kind }
    default:
      console.info(JSON.stringify({ event: 'terminal_mark_unknown', kind }))
      return null
  }
}

function toCommandMarks(sent: readonly BackendMark[]): CommandMark[] {
  return sent.map(toCommandMark).filter((mark) => mark !== null)
}

type Subscriptions = Pick<TerminalService, 'onOpened' | 'onOutput' | 'onEnded'>

function subscriptionsOf(events: TerminalEventSource): Subscriptions {
  return {
    onOpened: (listener) =>
      events.On('session:opened', ({ data }) => listener(toLiveSession(data))),
    onOutput: (id, listener) =>
      events.On('terminal:output', ({ data }) => {
        if (data.sessionId !== id) return
        listener(decodeBase64(data.chunk ?? ''), toCommandMarks(data.marks ?? []))
      }),
    onEnded: (id, listener) =>
      events.On('terminal:ended', ({ data }) => {
        if (data.sessionId === id) listener(data.reason as TerminalEndReason)
      }),
  }
}

/**
 * Creates the TerminalService that talks to the Go backend.
 *
 * @example createWailsTerminalService(terminalBindings, Events)
 */
export function createWailsTerminalService(
  bindings: TerminalBindings,
  events: TerminalEventSource,
): TerminalService {
  return {
    ...subscriptionsOf(events),
    openWithPassword: async (login) => bindings.OpenWithPassword(login),
    write: async (id, typed) => bindings.Write(id, encodeBase64(typed)),
    resize: async (id, size) => bindings.Resize(id, size),
    grantOutputCredit: async (id, bytes) => bindings.GrantOutputCredit(id, bytes),
    close: async (id) => bindings.Close(id),
    listSessions: async () => ((await bindings.ListSessions()) ?? []).map(toLiveSession),
  }
}
