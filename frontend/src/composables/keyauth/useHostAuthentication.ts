import { type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { KeyAuthService } from '../../services/keyauth/keyAuthService'
import type { HostId } from '../../types/hosts/host'
import type { AuthMethod, HostAuthentication } from '../../types/keyauth/authentication'
import type { HostFormSectionContext } from '../hosts/useHostForm'

/** The authentication fields of the host form. */
export interface HostAuthenticationFields {
  method: Ref<AuthMethod>
  keyPath: Ref<string>
  /** False until the saved value is known. Saving then leaves it as it is. */
  ready: Ref<boolean>
  /** Why the saved value could not be read. */
  failure: ShallowRef<CallFailure | null>
}

function sameAs(a: HostAuthentication, b: HostAuthentication): boolean {
  return a.method === b.method && a.keyPath === b.keyPath
}

/**
 * Reads how the host being edited authenticates, and saves it with the form
 * when the user changed it. A new host (`null`) starts with a password.
 *
 * @example const fields = useHostAuthentication(service, useHostFormSection(), host?.id ?? null)
 */
export function useHostAuthentication(
  service: KeyAuthService,
  form: HostFormSectionContext,
  id: HostId | null,
): HostAuthenticationFields {
  const method = ref<AuthMethod>('password')
  const keyPath = ref('')
  const ready = ref(id === null)
  const failure = shallowRef<CallFailure | null>(null)
  let saved: HostAuthentication = { method: 'password', keyPath: '' }

  async function readSaved(host: HostId): Promise<void> {
    try {
      saved = await service.read(host)
      method.value = saved.method
      keyPath.value = saved.keyPath
      ready.value = true
    } catch (error) {
      failure.value = readCallFailure(error)
    }
  }

  form.onSaved(async (host) => {
    const path = method.value === 'key' ? keyPath.value.trim() : ''
    const wanted: HostAuthentication = { method: method.value, keyPath: path }
    if (!ready.value || sameAs(wanted, saved)) return
    await service.save(host.id, wanted)
    saved = wanted
  })
  if (id !== null) void readSaved(id)
  return { method, keyPath, ready, failure }
}
