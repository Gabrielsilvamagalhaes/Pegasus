import { useI18n } from 'vue-i18n'
import type { CallFailure } from '../services/callFailure'

/**
 * Returns a function that explains a failure with the message of the feature
 * that owns its code, `<feature>.errors.<code>`. Any feature's failure can be
 * shown anywhere. A code without a message shows its detail.
 *
 * @example const textOf = useFailureText(); textOf(failure)
 */
export function useFailureText(): (failure: CallFailure) => string {
  const { t, te } = useI18n()
  return ({ code, detail, params }) => {
    const [feature, ...name] = code.split('.')
    const key = `${feature}.errors.${name.join('.')}`
    return t(te(key) ? key : 'failure.errors.unknown', { ...params, detail })
  }
}
