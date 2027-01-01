import type { InjectionKey } from 'vue'

/** A text of SQL on screen. */
export interface SqlEditor {
  /** What is selected, or the whole text without a selection. */
  chosenText(): string
  /** Takes the text of a read-only one. */
  show(text: string): void
  focus(): void
  /** Puts the cursor where the letters are now that their font is another. */
  followFont(): void
  dispose(): void
}

/** What an editor starts with, and what it tells. */
export interface SqlEditorOptions {
  text: string
  /** Names the text for a screen reader. */
  label: string
  isReadOnly: boolean
  onChanged(text: string): void
  /** The user pressed Ctrl+Enter. */
  onRun(): void
  /** The user pressed Ctrl+S. */
  onSave(): void
}

/** Draws an editor in an element. */
export type OpenSqlEditor = (host: HTMLElement, options: SqlEditorOptions) => SqlEditor

/** Loads the library when the first text of SQL is shown. */
export type LoadSqlEditor = () => Promise<OpenSqlEditor>

/**
 * Injects the loader of the SQL editor.
 *
 * @example const load = injectRequired(sqlEditorKey)
 */
export const sqlEditorKey: InjectionKey<LoadSqlEditor> = Symbol('SqlEditor')
