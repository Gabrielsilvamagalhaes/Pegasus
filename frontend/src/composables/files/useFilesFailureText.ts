import type { CallFailure } from '../../services/callFailure'
import { longSize } from '../../services/files/fileSize'
import { shownText } from '../../services/files/shownText'
import { useFailureText } from '../useFailureText'

function shownParams(params: CallFailure['params']): CallFailure['params'] {
  const shown = Object.entries(params).map(([name, value]) => [name, shownText(value)])
  const size = params.size === undefined ? {} : { size: longSize(Number(params.size)) }
  return { ...Object.fromEntries(shown), ...size }
}

/**
 * Explains a failure of the files service. The paths in it come from the server, so they
 * are made safe to show.
 *
 * @example const textOf = useFilesFailureText(); textOf(folder.failure)
 */
export function useFilesFailureText(): (failure: CallFailure) => string {
  const textOf = useFailureText()
  return (failure) =>
    textOf({ ...failure, detail: shownText(failure.detail), params: shownParams(failure.params) })
}
