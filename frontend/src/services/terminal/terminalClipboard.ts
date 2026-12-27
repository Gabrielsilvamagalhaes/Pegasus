import type { InjectionKey } from 'vue'

/** The system clipboard, as the terminal uses it. */
export interface TerminalClipboard {
  read(): Promise<string>
  write(text: string): Promise<void>
}

/** The part of the Wails clipboard API this service uses. */
export interface ClipboardRuntime {
  Text(): PromiseLike<string>
  SetText(text: string): PromiseLike<void>
}

/**
 * Creates the clipboard of the desktop. The webview's own API would ask for
 * permission to read.
 *
 * @example createWailsTerminalClipboard(Clipboard)
 */
export function createWailsTerminalClipboard(runtime: ClipboardRuntime): TerminalClipboard {
  return {
    read: async () => runtime.Text(),
    write: async (text) => runtime.SetText(text),
  }
}

/**
 * Injects the clipboard.
 *
 * @example const clipboard = injectRequired(terminalClipboardKey)
 */
export const terminalClipboardKey: InjectionKey<TerminalClipboard> = Symbol('TerminalClipboard')
