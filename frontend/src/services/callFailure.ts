/** Why a call to the backend failed: a code to translate plus a technical detail. */
export interface CallFailure {
  code: string
  detail: string
}

function isCodedCause(cause: unknown): cause is CallFailure {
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
 * becomes the code `unknown`.
 *
 * @example service.close(id).catch((error) => { failure.value = readCallFailure(error) })
 */
export function readCallFailure(error: unknown): CallFailure {
  if (error instanceof Error && isCodedCause(error.cause)) {
    return { code: error.cause.code, detail: error.cause.detail }
  }
  return { code: 'unknown', detail: error instanceof Error ? error.message : String(error) }
}
