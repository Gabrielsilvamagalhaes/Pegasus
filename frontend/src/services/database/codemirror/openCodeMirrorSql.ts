import { defaultKeymap, history, historyKeymap, indentWithTab } from '@codemirror/commands'
import { MySQL, sql } from '@codemirror/lang-sql'
import { bracketMatching, indentOnInput } from '@codemirror/language'
import { EditorState, type Extension, Prec } from '@codemirror/state'
import { drawSelection, EditorView, highlightSpecialChars, keymap } from '@codemirror/view'
import { editorTheme } from '../../files/codemirror/editorTheme'
import type { OpenSqlEditor, SqlEditorOptions } from '../sqlEditor'

const look = EditorView.theme({
  '.cm-content': { padding: '10px 0' },
  '.cm-line': { padding: '0 14px' },
  // "<>" and "!=" stay two signs each.
  '.cm-scroller': { fontVariantLigatures: 'none' },
})

const shown: Extension = [
  sql({ dialect: MySQL }),
  highlightSpecialChars(),
  EditorView.lineWrapping,
  // First, as the first of two wins.
  look,
  editorTheme,
]

function typed({ onChanged, onRun, onSave }: SqlEditorOptions): Extension {
  const key = (name: string, act: () => void) => ({
    key: name,
    run: () => {
      act()
      return true
    },
  })
  return [
    drawSelection(),
    history(),
    indentOnInput(),
    bracketMatching(),
    // Before the keys of the editor, where the same ones add a line.
    Prec.highest(keymap.of([key('Mod-Enter', onRun), key('Mod-s', onSave)])),
    keymap.of([...defaultKeymap, ...historyKeymap, indentWithTab]),
    EditorView.updateListener.of((update) => {
      if (update.docChanged) onChanged(update.state.doc.toString())
    }),
  ]
}

/**
 * Draws SQL with CodeMirror 6, to be written or to be read alone.
 *
 * @example app.provide(sqlEditorKey, async () => openCodeMirrorSql)
 */
export const openCodeMirrorSql: OpenSqlEditor = (host, options) => {
  const kind = options.isReadOnly
    ? [EditorState.readOnly.of(true), EditorView.editable.of(false)]
    : typed(options)
  const view = new EditorView({
    parent: host,
    state: EditorState.create({
      doc: options.text,
      extensions: [shown, kind, EditorView.contentAttributes.of({ 'aria-label': options.label })],
    }),
  })
  return {
    chosenText: () => {
      const { from, to } = view.state.selection.main
      return from === to ? view.state.doc.toString() : view.state.sliceDoc(from, to)
    },
    show: (text) =>
      view.dispatch({ changes: { from: 0, to: view.state.doc.length, insert: text } }),
    focus: () => view.focus(),
    followFont: () => view.requestMeasure(),
    dispose: () => view.destroy(),
  }
}
