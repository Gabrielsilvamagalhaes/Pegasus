import type { InjectionKey } from 'vue'
import type { Unsubscribe } from '../terminal/terminalService'

/** Told what closing the window ends and loses. */
export type CloseRequestListener = (activeSessions: number, unsavedFiles: number) => void

/** The window the backend keeps open while sessions are live or texts are not saved. */
export interface WindowCloseService {
  /** Told when closing was stopped and the user has to confirm it. */
  onCloseRequested(listener: CloseRequestListener): Unsubscribe
  /** Closes the window, ending every session. */
  confirmClose(): Promise<void>
  /** Tells the backend how many files have a text that is not saved. */
  noteUnsavedFiles(count: number): Promise<void>
}

/** The function Wails generates for WindowCloseGuard in internal/app. */
export interface WindowCloseBindings {
  ConfirmClose(): PromiseLike<void>
  NoteUnsavedFiles(count: number): PromiseLike<void>
}

/** The part of the Wails event API this service uses. */
export interface WindowCloseEventSource {
  On(
    name: 'window:close-requested',
    listener: (event: { data: { activeSessions: number; unsavedFiles: number } }) => void,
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
        listener(data.activeSessions, data.unsavedFiles),
      ),
    confirmClose: async () => bindings.ConfirmClose(),
    noteUnsavedFiles: async (count) => bindings.NoteUnsavedFiles(count),
  }
}

/**
 * Injects the window close service.
 *
 * @example const service = injectRequired(windowCloseServiceKey)
 */
export const windowCloseServiceKey: InjectionKey<WindowCloseService> = Symbol('WindowCloseService')
