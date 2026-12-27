import { type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { CredentialService } from '../../services/credentials/credentialService'
import type { HostId } from '../../types/hosts/host'

/** The calls about one kind of saved password, which other kinds have too. */
export type SavedPasswordCalls = Pick<
  CredentialService,
  'hasPassword' | 'savePassword' | 'forgetPassword'
>

/** Whether a host has a saved password. The password itself never comes back. */
export interface SavedPassword {
  saved: Ref<boolean>
  failure: ShallowRef<CallFailure | null>
  load(id: HostId): Promise<void>
  /** Rejects when the keyring refuses. The password is not kept here. */
  save(id: HostId, password: string): Promise<void>
  forget(id: HostId): Promise<void>
}

/**
 * The saved password of the host being edited.
 *
 * @example const { saved, load, forget } = useSavedPassword(service); await load(host.id)
 */
export function useSavedPassword(service: SavedPasswordCalls): SavedPassword {
  const saved = ref(false)
  const failure = shallowRef<CallFailure | null>(null)
  async function update(read: () => Promise<boolean>): Promise<void> {
    failure.value = null
    try {
      saved.value = await read()
    } catch (error) {
      failure.value = readCallFailure(error)
    }
  }
  return {
    saved,
    failure,
    load: (id) => update(() => service.hasPassword(id)),
    save: async (id, password) => {
      await service.savePassword(id, password)
      saved.value = true
    },
    forget: (id) => update(() => service.forgetPassword(id).then(() => false)),
  }
}
