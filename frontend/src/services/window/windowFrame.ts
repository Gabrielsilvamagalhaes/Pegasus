import type { InjectionKey } from 'vue'
import type { Unsubscribe } from '../terminal/terminalService'

/** The window itself. The system draws no title bar, so the header does its work. */
export interface WindowFrame {
  minimise(): Promise<void>
  toggleMaximise(): Promise<void>
  /** Asks first while sessions are live, as closing by the system does. */
  close(): Promise<void>
  isMaximised(): Promise<boolean>
  onMaximisedChange(listener: (isMaximised: boolean) => void): Unsubscribe
}

/** The part of the Wails window API this service uses. */
export interface WindowRuntime {
  Minimise(): PromiseLike<void>
  ToggleMaximise(): PromiseLike<void>
  Close(): PromiseLike<void>
  IsMaximised(): PromiseLike<boolean>
}

/** The part of the Wails event API this service uses. */
export interface WindowEventSource {
  On(
    name: 'common:WindowMaximise' | 'common:WindowUnMaximise',
    listener: (event: unknown) => void,
  ): () => void
}

/**
 * Creates the WindowFrame of the window that runs this code.
 *
 * @example createWailsWindowFrame(Window, Events)
 */
export function createWailsWindowFrame(
  window: WindowRuntime,
  events: WindowEventSource,
): WindowFrame {
  return {
    minimise: async () => window.Minimise(),
    toggleMaximise: async () => window.ToggleMaximise(),
    close: async () => window.Close(),
    isMaximised: async () => window.IsMaximised(),
    onMaximisedChange: (listener) => {
      const stops = [
        events.On('common:WindowMaximise', () => listener(true)),
        events.On('common:WindowUnMaximise', () => listener(false)),
      ]
      return () => {
        for (const stop of stops) stop()
      }
    },
  }
}

/**
 * Injects the window. Without one, as in a browser, there is nothing to control.
 *
 * @example const frame = inject(windowFrameKey, null)
 */
export const windowFrameKey: InjectionKey<WindowFrame> = Symbol('WindowFrame')
