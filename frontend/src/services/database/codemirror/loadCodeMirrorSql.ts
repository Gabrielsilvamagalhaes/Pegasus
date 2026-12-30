import type { LoadSqlEditor } from '../sqlEditor'

/**
 * Loads CodeMirror when the first query is opened.
 *
 * @example app.provide(sqlEditorKey, loadCodeMirrorSql)
 */
export const loadCodeMirrorSql: LoadSqlEditor = async () =>
  (await import('./openCodeMirrorSql')).openCodeMirrorSql
