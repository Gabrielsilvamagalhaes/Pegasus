import type { LoadSqlEditor } from '../sqlEditor'
import type { LoadSqlPainter } from '../sqlPainter'

/**
 * Loads CodeMirror when the first query is opened.
 *
 * @example app.provide(sqlEditorKey, loadCodeMirrorSql)
 */
export const loadCodeMirrorSql: LoadSqlEditor = async () =>
  (await import('./openCodeMirrorSql')).openCodeMirrorSql

/**
 * Loads the colors of SQL when the history is opened.
 *
 * @example app.provide(sqlPainterKey, loadMysqlPainter)
 */
export const loadMysqlPainter: LoadSqlPainter = async () =>
  (await import('./paintMysql')).paintMysql
