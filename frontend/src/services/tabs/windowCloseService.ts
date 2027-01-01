import type { InjectionKey } from 'vue'
import type { ChatAgentNumber } from '../../types/chatagents/chatAgent'
import type { Unsubscribe } from '../terminal/terminalService'

/** What closing the window ends and loses. */
export interface WindowLosses {
  activeSessions: number
  unsavedFiles: number
  /** Changes of database rows that were not applied. */
  unappliedChanges: number
  /** The agents of the chat that are cut off. */
  workingAgents: readonly ChatAgentNumber[]
  /** Whether the chat has several agents, which have numbers for the user then. */
  isSeveral: boolean
}

/** Told what closing the window ends and loses. */
export type CloseRequestListener = (losses: WindowLosses) => void

/** The window the backend keeps open while sessions are live or work would be lost. */
export interface WindowCloseService {
  /** Told when closing was stopped and the user has to confirm it. */
  onCloseRequested(listener: CloseRequestListener): Unsubscribe
  /** Closes the window, ending every session. */
  confirmClose(): Promise<void>
  /** Tells the backend how many files have a text that is not saved. */
  noteUnsavedFiles(count: number): Promise<void>
  /** Tells the backend how many changes of databases wait to be applied. */
  noteUnappliedChanges(count: number): Promise<void>
}

/** As the backend sends them: an empty list of Go is null. */
export type SentWindowLosses = Omit<WindowLosses, 'workingAgents'> & {
  workingAgents: ChatAgentNumber[] | null
}

/** The function Wails generates for WindowCloseGuard in internal/app. */
export interface WindowCloseBindings {
  ConfirmClose(): PromiseLike<void>
  NoteUnsavedFiles(count: number): PromiseLike<void>
  NoteUnappliedChanges(count: number): PromiseLike<void>
}

/** The part of the Wails event API this service uses. */
export interface WindowCloseEventSource {
  On(
    name: 'window:close-requested',
    listener: (event: { data: SentWindowLosses }) => void,
  ): () => void
}

/**
 * Creates the WindowCloseService that talks to the Go backend.
 *
 * @example createWailsWindowCloseService(windowCloseBindings, Events)
 */
export function createWailsWindowCloseService(
  bindings: WindowCloseBindings,
  events: WindowCloseEventSource,
): WindowCloseService {
  return {
    onCloseRequested: (listener) =>
      events.On('window:close-requested', ({ data }) =>
        listener({ ...data, workingAgents: data.workingAgents ?? [] }),
      ),
    confirmClose: async () => bindings.ConfirmClose(),
    noteUnsavedFiles: async (count) => bindings.NoteUnsavedFiles(count),
    noteUnappliedChanges: async (count) => bindings.NoteUnappliedChanges(count),
  }
}

/**
 * Injects the window close service.
 *
 * @example const service = injectRequired(windowCloseServiceKey)
 */
export const windowCloseServiceKey: InjectionKey<WindowCloseService> = Symbol('WindowCloseService')
