import type { LoadEditorKit } from '../editorKit'

/**
 * Loads CodeMirror when the first file is opened: most sessions never need it.
 *
 * @example app.provide(editorKitKey, loadCodeMirrorKit)
 */
export const loadCodeMirrorKit: LoadEditorKit = async (phrases) =>
  (await import('./codeMirrorKit')).createCodeMirrorKit(phrases)
