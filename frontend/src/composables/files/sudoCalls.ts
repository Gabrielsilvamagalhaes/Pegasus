import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { SudoQuestion } from '../../types/files/openFile'

/** Something of the server that one call at a time works on, and that sudo can be asked about. */
export interface CallHolder {
  isBusy: boolean
  /** Why the last call failed. */
  trouble: CallFailure | null
  question: SudoQuestion | null
}

/** What the user can answer by typing the password, which the second kind was not. */
const questionCodes = ['files.sudo_password_needed', 'files.sudo_refused', 'sudo.invalid_password']

/**
 * Whether a failure of a call by sudo is solved by typing the password.
 *
 * @example if (wantsPassword(failure)) askForIt()
 */
export function wantsPassword({ code }: CallFailure): boolean {
  return questionCodes.includes(code)
}

/** Runs one call at a time for a holder, and hands over why it failed. */
async function runAlone(
  holder: CallHolder,
  call: () => Promise<void>,
  onFailed: (failure: CallFailure) => void,
): Promise<void> {
  if (holder.isBusy) return
  holder.isBusy = true
  try {
    await call()
  } catch (error) {
    onFailed(readCallFailure(error))
  } finally {
    holder.isBusy = false
  }
}

/**
 * Makes a call as the user of the session and keeps why it failed.
 *
 * @example await attempt(file, () => read(file))
 */
export function attempt(holder: CallHolder, call: () => Promise<void>): Promise<void> {
  const run = async () => {
    await call()
    holder.trouble = null
  }
  return runAlone(holder, run, (failure) => {
    holder.trouble = failure
  })
}

/**
 * Makes a call by sudo, without a password first: one can be saved, and some servers ask
 * for none. Where sudo wants one the question stays in the holder, and its `send` makes
 * the call again with what the user typed. `call` clears the trouble it solves.
 *
 * @example await attemptAsRoot(file, 'open', (password) => readAsRoot(file, password))
 */
export function attemptAsRoot(
  holder: CallHolder,
  kind: SudoQuestion['kind'],
  call: (password: string) => Promise<void>,
  typed = '',
): Promise<void> {
  const run = async () => {
    await call(typed)
    holder.question = null
  }
  const send = (password: string) => attemptAsRoot(holder, kind, call, password)
  return runAlone(holder, run, (failure) => {
    const isAsked = wantsPassword(failure)
    const isRefused = failure.code !== 'files.sudo_password_needed'
    holder.question = isAsked ? { kind, isRefused, send } : null
    if (!isAsked) holder.trouble = failure
  })
}
