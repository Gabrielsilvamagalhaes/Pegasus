import { computed, type Ref, ref, type ShallowRef, shallowRef, type WritableComputedRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { SshKeyService } from '../../services/keyauth/sshKeyService'
import type { KeyWish, MadeKey, NewKeyKind } from '../../types/keyauth/sshKey'
import { newKeyName } from './newKeyName'

/** The key to make, without its passphrase, which never is reactive state. */
export interface NewKeyFields {
  /** Suggested until somebody types another one. */
  name: WritableComputedRef<string>
  kind: Ref<NewKeyKind>
  comment: Ref<string>
  making: Ref<boolean>
  failure: ShallowRef<CallFailure | null>
  /** Resolves to null when no key was made, and then `failure` says why. */
  generate(secret: Pick<KeyWish, 'passphrase' | 'keepPassphrase'>): Promise<MadeKey | null>
}

/**
 * State of the form for a new key, which is for `host`.
 *
 * @example const { name, generate } = useNewKey(service, 'web-1'); await generate(secret)
 */
export function useNewKey(service: SshKeyService, host: string): NewKeyFields {
  const typedName = ref<string | null>(null)
  const kind = ref<NewKeyKind>('ed25519')
  const comment = ref('')
  const making = ref(false)
  const failure = shallowRef<CallFailure | null>(null)
  const name = computed({
    get: () => typedName.value ?? newKeyName(kind.value, host),
    set: (typed) => {
      typedName.value = typed
      failure.value = null
    },
  })

  async function suggestComment(): Promise<void> {
    const suggested = await service.defaultComment()
    comment.value ||= suggested
  }

  async function generate(
    secret: Pick<KeyWish, 'passphrase' | 'keepPassphrase'>,
  ): Promise<MadeKey | null> {
    if (making.value) return null
    making.value = true
    failure.value = null
    try {
      const wish = { name: name.value, kind: kind.value, comment: comment.value }
      return await service.generate({ ...wish, ...secret })
    } catch (error) {
      failure.value = readCallFailure(error)
      return null
    } finally {
      making.value = false
    }
  }

  // Without a suggestion the comment is simply empty.
  suggestComment().catch(() => {})
  return { name, kind, comment, making, failure, generate }
}
