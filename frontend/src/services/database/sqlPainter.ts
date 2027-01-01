import type { InjectionKey } from 'vue'

/** A piece of SQL in one color. */
export interface PaintedSql {
  text: string
  /** The classes of its color, or nothing for plain text. */
  look: string
}

/** Cuts a text of SQL into its colors. */
export type PaintSql = (text: string) => PaintedSql[]

/** Loads the library that knows the colors, which the editor shares. */
export type LoadSqlPainter = () => Promise<PaintSql>

/**
 * Injects the loader of the colors for SQL outside an editor.
 *
 * @example const load = injectRequired(sqlPainterKey)
 */
export const sqlPainterKey: InjectionKey<LoadSqlPainter> = Symbol('SqlPainter')
