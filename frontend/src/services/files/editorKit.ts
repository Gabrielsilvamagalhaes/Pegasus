import type { InjectionKey } from 'vue'
import type { Unsubscribe } from '../terminal/terminalService'

/** A text on its way to the server. */
export interface TextToSave {
  text: string
  /** Call it once the server has the text: only what was typed since is unsaved then. */
  saved(): void
}

/** One text with what can be undone. It outlives the editor that shows it. */
export interface EditorBuffer {
  /** Whether it differs from what the server has. */
  isChanged(): boolean
  /** The text with the byte order mark and the line ends of the file. */
  toSave(): TextToSave
  /** Puts the text of the server in its place, which the user can undo. */
  load(text: string): void
  /** Puts another text in its place, as if the user had typed it. */
  write(text: string): void
  onChanged(listener: () => void): Unsubscribe
}

/** An editor on screen, which shows one buffer at a time. */
export interface EditorScreen {
  /** `label` names the text for a screen reader. */
  show(buffer: EditorBuffer, label: string): void
  focus(): void
  /** Puts the cursor at the start of a line, counted from 1, and shows it. */
  goToLine(line: number): void
  /** Puts the cursor and the selection where the letters are now that their font is another. */
  followFont(): void
  dispose(): void
}

/** Two texts of one file, as they are on the server and here. */
export interface TextDifference {
  path: string
  theirs: string
  mine: string
}

/** The words that the library shows, each under the English text it has for it. */
export type EditorPhrases = Record<string, string>

/** What the editor needs from the library that draws it. */
export interface EditorKit {
  /** `path` decides the colours. */
  createBuffer(path: string, text: string): EditorBuffer
  /** `isSaveKey` is asked at each press, so what the user changes counts at once. */
  openScreen(
    host: HTMLElement,
    options: { isSaveKey(pressed: KeyboardEvent): boolean; onSave(): void },
  ): EditorScreen
  /** Draws what differs between two texts, to be read alone. Returns how to remove it. */
  showDifference(host: HTMLElement, difference: TextDifference): () => void
}

/** Loads the library when the first file is opened. */
export type LoadEditorKit = (phrases: EditorPhrases) => Promise<EditorKit>

/**
 * Injects the loader of the editor.
 *
 * @example const loadKit = injectRequired(editorKitKey)
 */
export const editorKitKey: InjectionKey<LoadEditorKit> = Symbol('EditorKit')
