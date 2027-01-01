import type { BlockTexts } from '../../services/terminal/blocks/blockLayers'
import { createCoalescedSender } from '../../services/terminal/coalescedSender'
import type { DescribeLoss } from '../../services/terminal/resume/resumeTerminal'
import type { UsedCommands } from '../../services/terminal/suggestions/drawSuggestion'
import type { TerminalClipboard } from '../../services/terminal/terminalClipboard'
import type { OpenTerminalScreen, TerminalScreen } from '../../services/terminal/terminalScreen'
import type { TerminalService } from '../../services/terminal/terminalService'
import type { ReadShortcut, TerminalShortcut } from '../../services/terminal/terminalShortcuts'
import type { FontFamily } from '../../types/fonts/font'
import type { TerminalSessionId, TerminalSize } from '../../types/terminal/terminal'
import type { TerminalPreferences } from '../../types/terminal/terminalPreferences'
import type { Theme } from '../../types/themes/theme'

/**
 * How much output may be on its way to the screen. Larger windows raise
 * throughput; smaller ones make Ctrl+C take effect sooner.
 */
export const outputWindowBytes = 256 * 1024

/** A shortcut that changes the font size of every terminal. */
export type FontShortcut = Exclude<TerminalShortcut, 'copy' | 'paste'>

/** A session drawn on screen. */
export interface AttachedTerminal {
  focus(): void
  setFontSize(pixels: number): void
  setFontFamily(family: FontFamily): void
  setCursor(preferences: TerminalPreferences): void
  setTheme(theme: Theme): void
  /** While the input is off, what the user types goes nowhere. */
  setInputOn(isOn: boolean): void
  /** Goes on with another session under the output of the lost one. */
  resume(id: TerminalSessionId, describe: DescribeLoss): Promise<void>
  detach(): void
}

/** Connects a session to a terminal on screen. */
export interface TerminalStream {
  /** Draws the session inside `container` until `detach`. */
  attach(container: HTMLElement, id: TerminalSessionId): AttachedTerminal
}

/** What the terminal needs besides the session. */
export interface TerminalComforts {
  clipboard: TerminalClipboard
  blockTexts: BlockTexts
  /** Left out for a server without a history. */
  commands?: UsedCommands
  onFontShortcut(shortcut: FontShortcut): void
  /** What the user gave to a key press. */
  shortcutOf: ReadShortcut
  /** Asked each time something was selected. */
  copiesSelection(): boolean
  /** Told where the shell of a session is, at each prompt. Empty when that is not known. */
  onDirectory(id: TerminalSessionId, directory: string): void
  /** Told each size that a terminal takes. */
  onSize(size: TerminalSize): void
}

function concatBytes(first: Uint8Array, second: Uint8Array): Uint8Array {
  const joined = new Uint8Array(first.length + second.length)
  joined.set(first)
  joined.set(second, first.length)
  return joined
}

/** Calls also fail when the session ends under them, which the UI shows by itself. */
function logCallFailure(error: unknown): void {
  console.info(JSON.stringify({ event: 'terminal_call_failed', reason: String(error) }))
}

/** What goes from a terminal to its session, and the way to stop what comes back. */
interface SessionLink {
  type(typed: Uint8Array): void
  resize(size: TerminalSize): void
  stop(): void
}

/** Each session has senders of its own, so that nothing typed for one gets to the next. */
function sendersOf(
  service: TerminalService,
  id: TerminalSessionId,
): Pick<SessionLink, 'type' | 'resize'> {
  return {
    type: createCoalescedSender<Uint8Array>({
      merge: concatBytes,
      send: (typed) => service.write(id, typed),
      onFailure: logCallFailure,
    }),
    resize: createCoalescedSender<TerminalSize>({
      merge: (_, latest) => latest,
      send: (size) => service.resize(id, size),
      onFailure: logCallFailure,
    }),
  }
}

/** Tells whether the text got to the clipboard. An empty one leaves it as it is. */
async function copyText(text: string, clipboard: TerminalClipboard): Promise<boolean> {
  if (!text) return false
  try {
    await clipboard.write(text)
    return true
  } catch (error) {
    logCallFailure(error)
    return false
  }
}

function handleShortcuts(screen: TerminalScreen, comforts: TerminalComforts): void {
  screen.onSelected((text) => {
    if (comforts.copiesSelection()) void copyText(text, comforts.clipboard)
  })
  screen.onShortcut(comforts.shortcutOf, (shortcut) => {
    if (shortcut === 'copy') void copyText(screen.selection(), comforts.clipboard)
    else if (shortcut === 'paste') {
      comforts.clipboard
        .read()
        .then((text) => screen.paste(text))
        .catch(logCallFailure)
    } else comforts.onFontShortcut(shortcut)
  })
}

/** Draws the output as fast as the screen takes it, and no faster. */
function receiveOutput(
  screen: TerminalScreen,
  service: TerminalService,
  id: TerminalSessionId,
  comforts: TerminalComforts,
): () => void {
  const grantCredit = createCoalescedSender<number>({
    merge: (pending, next) => pending + next,
    send: (bytes) => service.grantOutputCredit(id, bytes),
    onFailure: logCallFailure,
  })
  const stopOutput = service.onOutput(id, (chunk, marks) => {
    // A chunk that only carries marks is empty and used no credit.
    const onParsed = () => chunk.length > 0 && grantCredit(chunk.length)
    screen.write(chunk, onParsed, marks)
    for (const mark of marks) if (mark.kind === 'prompt') comforts.onDirectory(id, mark.directory)
  })
  grantCredit(outputWindowBytes)
  return stopOutput
}

type Appearance = Omit<AttachedTerminal, 'resume' | 'detach'>

function appearanceOf(screen: TerminalScreen): Appearance {
  return {
    focus: () => screen.focus(),
    setFontSize: (pixels) => screen.setFontSize(pixels),
    setFontFamily: (family) => screen.setFontFamily(family),
    setCursor: (chosen) => screen.setCursor(chosen.cursorShape, chosen.isCursorBlinking),
    setTheme: (theme) => screen.setTheme(theme),
    setInputOn: (isOn) => screen.setInputOn(isOn),
  }
}

/** Joins a screen to one session at a time, which starts with `id`. */
function linkSessions(
  screen: TerminalScreen,
  id: TerminalSessionId,
  connect: (id: TerminalSessionId) => SessionLink,
  onSize: TerminalComforts['onSize'],
): Pick<AttachedTerminal, 'resume' | 'detach'> {
  let link: SessionLink | null = null
  let isDetached = false
  screen.onInput((typed) => link?.type(typed))
  screen.onResize((size) => {
    onSize(size)
    link?.resize(size)
  })
  link = connect(id)
  return {
    resume: async (next, describe) => {
      link?.stop()
      link = null
      // The backend holds the output of the session back until it is granted credit.
      await screen.startOver(describe)
      if (isDetached) return
      link = connect(next)
      link.resize(screen.size())
    },
    detach: () => {
      isDetached = true
      link?.stop()
      screen.dispose()
    },
  }
}

/**
 * Carries input, size, paced output and clipboard between sessions and screens.
 *
 * @example const terminal = useTerminalStream(service, openScreen, comforts).attach(element, id)
 */
export function useTerminalStream(
  service: TerminalService,
  openScreen: OpenTerminalScreen,
  comforts: TerminalComforts,
): TerminalStream {
  function attach(container: HTMLElement, id: TerminalSessionId): AttachedTerminal {
    const { clipboard, blockTexts, commands } = comforts
    const screen = openScreen(container, {
      texts: blockTexts,
      onCopyOutput: (output) => copyText(output, clipboard),
      commands,
    })
    const connect = (session: TerminalSessionId) => ({
      ...sendersOf(service, session),
      stop: receiveOutput(screen, service, session, comforts),
    })
    handleShortcuts(screen, comforts)
    return { ...appearanceOf(screen), ...linkSessions(screen, id, connect, comforts.onSize) }
  }

  return { attach }
}
