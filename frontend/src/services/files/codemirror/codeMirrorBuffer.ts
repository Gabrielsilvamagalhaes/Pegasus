import {
  defaultKeymap,
  history,
  historyKeymap,
  indentWithTab,
  isolateHistory,
} from '@codemirror/commands'
import { bracketMatching, indentOnInput, indentUnit } from '@codemirror/language'
import { search, searchKeymap } from '@codemirror/search'
import {
  Compartment,
  EditorState,
  type Extension,
  type StateEffect,
  Text,
  type TransactionSpec,
} from '@codemirror/state'
import {
  drawSelection,
  EditorView,
  highlightActiveLine,
  highlightActiveLineGutter,
  highlightSpecialChars,
  keymap,
  lineNumbers,
} from '@codemirror/view'
import type { EditorBuffer, EditorPhrases, TextToSave } from '../editorKit'
import { readTextForm, type TextForm, writeTextForm } from '../textForm'
import { editorTheme } from './editorTheme'
import { indentOf } from './indentOf'
import { languageOf } from './languageNames'
import { loadLanguage } from './loadLanguage'

/**
 * Lines end with \n alone, whatever else the text has: a \r in a mixed text is a
 * character like others and stays where it is.
 */
export const plainLines: Extension = EditorState.lineSeparator.of('\n')

const usual: Extension = [
  plainLines,
  EditorView.clipboardInputFilter.of((pasted) => pasted.replace(/\r\n?/g, '\n')),
  lineNumbers(),
  highlightActiveLineGutter(),
  highlightActiveLine(),
  highlightSpecialChars(),
  drawSelection(),
  history(),
  indentOnInput(),
  bracketMatching(),
  search({ top: true }),
  keymap.of([...defaultKeymap, ...historyKeymap, ...searchKeymap, indentWithTab]),
  editorTheme,
]

/** A text in CodeMirror. It lives on without a view, as when its tab is not in front. */
export class CodeMirrorBuffer implements EditorBuffer {
  private readonly language = new Compartment()
  private readonly listeners = new Set<() => void>()
  private view: EditorView | null = null
  private form: TextForm
  private state: EditorState
  /** What the server has. */
  private saved: Text
  /** Where the view was when it went to another text. */
  private place: StateEffect<unknown> | null = null

  constructor(path: string, text: string, phrases: EditorPhrases) {
    const { body, form } = readTextForm(text)
    this.form = form
    this.saved = Text.of(body.split('\n'))
    this.state = EditorState.create({
      doc: this.saved,
      extensions: [
        usual,
        indentUnit.of(indentOf(this.saved.iterLines())),
        EditorState.phrases.of(phrases),
        this.language.of([]),
        EditorView.updateListener.of(({ state }) => this.follow(state)),
      ],
    })
    void this.colour(path)
  }

  isChanged(): boolean {
    return !this.state.doc.eq(this.saved)
  }

  toSave(): TextToSave {
    const sent = this.state.doc
    return {
      text: writeTextForm(sent.toString(), this.form),
      saved: () => {
        this.saved = sent
        this.tell()
      },
    }
  }

  load(text: string): void {
    const { body, form } = readTextForm(text)
    this.form = form
    const doc = this.state.toText(body)
    this.saved = doc
    this.change({
      changes: { from: 0, to: this.state.doc.length, insert: doc },
      selection: { anchor: Math.min(this.state.selection.main.head, doc.length) },
      annotations: isolateHistory.of('full'),
    })
    this.tell()
  }

  write(text: string): void {
    this.change({ changes: { from: 0, to: this.state.doc.length, insert: text } })
    this.tell()
  }

  onChanged(listener: () => void): () => void {
    this.listeners.add(listener)
    return () => this.listeners.delete(listener)
  }

  /** Shows the text in a view, which takes the changes from then on. */
  attach(view: EditorView): void {
    this.view = view
    view.setState(this.state)
    if (this.place) view.dispatch({ effects: this.place })
  }

  detach(): void {
    this.place = this.view?.scrollSnapshot() ?? null
    this.view = null
  }

  private follow(state: EditorState): void {
    const isEdited = state.doc !== this.state.doc
    this.state = state
    if (isEdited) this.tell()
  }

  private change(spec: TransactionSpec): void {
    if (this.view) this.view.dispatch(spec)
    else this.state = this.state.update(spec).state
  }

  private tell(): void {
    for (const listener of this.listeners) listener()
  }

  private async colour(path: string): Promise<void> {
    const name = languageOf(path, this.state.doc.line(1).text)
    if (!name) return
    try {
      this.change({ effects: this.language.reconfigure(await loadLanguage(name)) })
    } catch (error) {
      // The text is as good without colours.
      console.info(JSON.stringify({ event: 'language_load_failed', name, reason: String(error) }))
    }
  }
}
