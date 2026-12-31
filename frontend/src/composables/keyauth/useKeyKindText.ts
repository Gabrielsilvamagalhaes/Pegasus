import { useI18n } from 'vue-i18n'
import type { HeldKey } from '../../types/keyauth/sshKey'
import { keyAlgorithmName } from './keyAlgorithm'

/**
 * Returns a function that says what kind a key of ssh-agent is, such as "RSA 4096" or
 * "ED25519, security key".
 *
 * @example const kindOf = useKeyKindText(); kindOf(key)
 */
export function useKeyKindText(): (key: Pick<HeldKey, 'algorithm' | 'bits'>) => string {
  const { t } = useI18n()
  return ({ algorithm: ssh, bits }) => {
    if (bits) return t('keyauth.agent.rsa', { bits })
    const algorithm = t(`keyauth.file.algorithm.${keyAlgorithmName(ssh)}`)
    return ssh.startsWith('sk-') ? t('keyauth.agent.securityKey', { algorithm }) : algorithm
  }
}
