import { useI18n } from 'vue-i18n'
import type { CallFailure } from '../../services/callFailure'
import type { DatabaseConnection } from '../../types/database/connection'
import { useFailureText } from '../useFailureText'
import { useDatabasePlace } from './useDatabasePlace'

/** A failure in the words of the interface. */
export interface ExplainedFailure {
  title: string
  text: string
  /** What MySQL calls it, such as "MySQL error 1146". Empty for a failure of Pegasus. */
  code: string
}

const titled = [
  'login_refused',
  'loginSaved',
  'not_encrypted',
  'read_only',
  'row_changed',
  'unknown_outcome',
  'too_slow',
  'stopped',
]

/**
 * Returns a function that explains a failure of a database with a title. `isApplying` is
 * for changes, of which none is kept then.
 *
 * @example const explain = useDatabaseFailureText(); explain(failure, connection).title
 */
export function useDatabaseFailureText(): (
  failure: CallFailure,
  connection: DatabaseConnection | null,
  isApplying?: boolean,
) => ExplainedFailure {
  const { t } = useI18n()
  const textOf = useFailureText()
  const { serverOf } = useDatabasePlace()

  function titleOf({ code, params }: CallFailure, connection: DatabaseConnection | null): string {
    const kind = code.replace('database.', '')
    if (kind === 'unreachable') {
      const isDirect = connection?.reach !== 'server'
      const server = connection ? serverOf(connection) : ''
      return t(`database.titles.${isDirect ? 'unreachableDirect' : kind}`, { ...params, server })
    }
    if (titled.includes(kind)) return t(`database.titles.${kind}`, params)
    return params.code ? t('database.state.code', params) : t('database.titles.other')
  }

  function explained(failure: CallFailure, connection: DatabaseConnection | null) {
    const { params } = failure
    const place = params.statement ? ` ${t('database.state.statement', params)}` : ''
    const title = titleOf(failure, connection)
    const code = params.code ? t('database.state.code', params) : ''
    return { title, text: textOf(failure) + place, code: code === title ? '' : code }
  }

  return (failure, connection, isApplying = false) => {
    const said = explained(failure, connection)
    const isPlain = !titled.includes(failure.code.replace('database.', ''))
    if (!isApplying || !isPlain) return said
    const code = failure.params.code ? t('database.state.code', failure.params) : ''
    return { ...said, title: t('database.titles.notApplied'), code }
  }
}
