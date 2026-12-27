/**
 * Why a call to the backend failed. `code` is `<feature>.<code>`, translated
 * under `<feature>.errors.<code>` with `params`; `detail` is technical text.
 */
export interface CallFailure {
  code: string
  detail: string
  params: Record<string, string>
}

/** What the backend sends: CodedError in internal/app, whose params may be left out. */
type CodedCause = Omit<CallFailure, 'params'> & Partial<Pick<CallFailure, 'params'>>

function isCodedCause(cause: unknown): cause is CodedCause {
  return (
    typeof cause === 'object' &&
    cause !== null &&
    'code' in cause &&
    typeof cause.code === 'string' &&
    'detail' in cause &&
    typeof cause.detail === 'string'
  )
}

/**
 * Reads the code a backend service attached to a rejected call. Anything else
 * becomes the code `failure.unknown`.
 *
 * @example service.close(id).catch((error) => { failure.value = readCallFailure(error) })
 */
export function readCallFailure(error: unknown): CallFailure {
  if (error instanceof Error && isCodedCause(error.cause)) {
    const { code, detail, params } = error.cause
    return { code, detail, params: params ?? {} }
  }
  const detail = error instanceof Error ? error.message : String(error)
  return { code: 'failure.unknown', detail, params: {} }
}
