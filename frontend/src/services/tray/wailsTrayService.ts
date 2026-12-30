import type { TrayState } from '../../types/tray/trayState'
import type { TrayService } from './trayService'

/** The functions Wails generates for TrayService in internal/app. */
export interface TrayBindings {
  TrayState(): PromiseLike<TrayState>
  SetKeepsRunning(keepsRunning: boolean): PromiseLike<void>
}

/** The part of the Wails event API this service uses. */
export interface TrayEventSource {
  On(name: 'tray:requests-wanted', listener: () => void): () => void
}

/**
 * Creates the TrayService that talks to the Go backend.
 *
 * @example createWailsTrayService(trayBindings, Events)
 */
export function createWailsTrayService(
  bindings: TrayBindings,
  events: TrayEventSource,
): TrayService {
  return {
    state: async () => bindings.TrayState(),
    setKeepsRunning: async (keepsRunning) => bindings.SetKeepsRunning(keepsRunning),
    onRequestsWanted: (listener) => events.On('tray:requests-wanted', () => listener()),
  }
}
