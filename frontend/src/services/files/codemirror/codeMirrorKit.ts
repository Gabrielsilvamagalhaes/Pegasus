import { unifiedMergeView } from '@codemirror/merge'
import { EditorState } from '@codemirror/state'
import { EditorView, highlightSpecialChars, lineNumbers } from '@codemirror/view'
import type { EditorKit, EditorPhrases, EditorScreen, TextDifference } from '../editorKit'
import { CodeMirrorBuffer, plainLines } from './codeMirrorBuffer'
import { editorTheme } from './editorTheme'
import './codeMirror.css'

type ScreenOptions = Parameters<EditorKit['openScreen']>[1]

/** One view for all texts. The key that saves is heard here and not in a text, which
 * knows no screen. */
function openScreen(host: HTMLElement, { isSaveKey, onSave }: ScreenOptions): EditorScreen {
  const view = new EditorView({ parent: host })
  let shown: CodeMirrorBuffer | null = null
  const onKeydown = (event: KeyboardEvent) => {
    if (!isSaveKey(event)) return
    event.preventDefault()
    onSave()
  }
  host.addEventListener('keydown', onKeydown)
  return {
    show: (buffer, label) => {
      if (buffer === shown || !(buffer instanceof CodeMirrorBuffer)) return
      shown?.detach()
      shown = buffer
      buffer.attach(view)
      view.contentDOM.setAttribute('aria-label', label)
    },
    focus: () => view.focus(),
    goToLine: (line) => {
      const { lines } = view.state.doc
      const { from } = view.state.doc.line(Math.min(Math.max(line, 1), lines))
      view.dispatch({ selection: { anchor: from }, scrollIntoView: true })
      view.focus()
    },
    // CodeMirror draws both from what it measured, and measures again for a new selection.
    followFont: () => view.dispatch({ selection: view.state.selection }),
    dispose: () => {
      shown?.detach()
      host.removeEventListener('keydown', onKeydown)
      view.destroy()
    },
  }
}

/** The texts are compared as they are, so that a change of line ends alone shows too. */
function showDifference(
  host: HTMLElement,
  { theirs, mine }: TextDifference,
  phrases: EditorPhrases,
): () => void {
  const view = new EditorView({
    parent: host,
    state: EditorState.create({
      doc: mine,
      extensions: [
        plainLines,
        EditorState.readOnly.of(true),
        EditorState.phrases.of(phrases),
        lineNumbers(),
        highlightSpecialChars(),
        unifiedMergeView({
          original: theirs,
          mergeControls: false,
          collapseUnchanged: { margin: 3, minSize: 6 },
        }),
        editorTheme,
      ],
    }),
  })
  return () => view.destroy()
}

/**
 * The editor drawn by CodeMirror 6, the only module that knows it with those beside it.
 *
 * @example app.provide(editorKitKey, async (phrases) => createCodeMirrorKit(phrases))
 */
export function createCodeMirrorKit(phrases: EditorPhrases): EditorKit {
  return {
    createBuffer: (path, text) => new CodeMirrorBuffer(path, text, phrases),
    openScreen,
    showDifference: (host, difference) => showDifference(host, difference, phrases),
  }
}
