import { onMounted, type ShallowRef, shallowRef } from 'vue'
import { type PaintSql, sqlPainterKey } from '../../services/database/sqlPainter'
import { injectRequired } from '../../services/injectRequired'

/**
 * Gives the colors for SQL outside an editor. Until they are loaded all of it is plain.
 *
 * @example const paint = useSqlPaint(); paint.value('SELECT 1')
 */
export function useSqlPaint(): ShallowRef<PaintSql> {
  const load = injectRequired(sqlPainterKey)
  const paint = shallowRef<PaintSql>((text) => [{ text, look: '' }])
  onMounted(async () => {
    paint.value = await load()
  })
  return paint
}
