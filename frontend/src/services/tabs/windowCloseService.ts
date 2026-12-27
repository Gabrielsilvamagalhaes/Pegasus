import type { InjectionKey } from 'vue'
import type { Unsubscribe } from '../terminal/terminalService'

/** The window the backend keeps open while sessions are live. */
export interface WindowCloseService {
  /** Told when closing was stopped and the user has to confirm it. */
  onCloseRequested(listener: (activeSessions: number) => void): Unsubscribe
  /** Closes the window, ending every session. */
  confirmClose(): Promise<void>
}

/** The function Wails generates for WindowCloseGuard in internal/app. */
export interface WindowCloseBindings {
  ConfirmClose(): PromiseLike<void>
}

/** The part of the Wails event API this service uses. */
export interface WindowCloseEventSource {
  On(
    name: 'window:close-requested',
    listener: (event: { data: { activeSessions: number } }) => void,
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
      events.On('window:close-requested', ({ data }) => listener(data.activeSessions)),
    confirmClose: async () => bindings.ConfirmClose(),
  }
}

/**
 * Injects the window close service.
 *
 * @example const service = injectRequired(windowCloseServiceKey)
 */
export const windowCloseServiceKey: InjectionKey<WindowCloseService> = Symbol('WindowCloseService')
