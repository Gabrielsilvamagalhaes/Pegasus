import { type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { KeyAuthService } from '../../services/keyauth/keyAuthService'
import type { HostId } from '../../types/hosts/host'
import type { AuthMethod, HostAuthentication } from '../../types/keyauth/authentication'
import type { HostFormSectionContext } from '../hosts/useHostForm'
import { assertKeyPath } from './assertKeyPath'

/** The authentication fields of the host form. */
export interface HostAuthenticationFields {
  method: Ref<AuthMethod>
  keyPath: Ref<string>
  /** False until the saved value is known. Saving then leaves it as it is. */
  ready: Ref<boolean>
  /** Why the saved value could not be read. */
  failure: ShallowRef<CallFailure | null>
}

/** The fields and the value the backend holds for them. */
interface AuthenticationState extends HostAuthenticationFields {
  saved: HostAuthentication
}

function sameAs(a: HostAuthentication, b: HostAuthentication): boolean {
  return a.method === b.method && a.keyPath === b.keyPath
}

function newState(id: HostId | null): AuthenticationState {
  return {
    method: ref<AuthMethod>('password'),
    keyPath: ref(''),
    ready: ref(id === null),
    failure: shallowRef<CallFailure | null>(null),
    saved: { method: 'password', keyPath: '' },
  }
}

async function readSaved(
  service: KeyAuthService,
  state: AuthenticationState,
  id: HostId,
): Promise<void> {
  try {
    state.saved = await service.read(id)
    state.method.value = state.saved.method
    state.keyPath.value = state.saved.keyPath
    state.ready.value = true
  } catch (error) {
    state.failure.value = readCallFailure(error)
  }
}

async function saveChanged(
  service: KeyAuthService,
  state: AuthenticationState,
  id: HostId,
): Promise<void> {
  const method = state.method.value
  const wanted = { method, keyPath: method === 'key' ? state.keyPath.value.trim() : '' }
  if (!state.ready.value || sameAs(wanted, state.saved)) return
  await service.save(id, wanted)
  state.saved = wanted
}

/**
 * Reads how the host being edited authenticates, and saves it with the form
 * when the user changed it. A key path that cannot be used stops the host from
 * being saved. A new host (`null`) starts with a password.
 *
 * @example const fields = useHostAuthentication(service, useHostFormSection(), host?.id ?? null)
 */
export function useHostAuthentication(
  service: KeyAuthService,
  form: HostFormSectionContext,
  id: HostId | null,
): HostAuthenticationFields {
  const state = newState(id)
  form.beforeSave(() => {
    if (state.ready.value && state.method.value === 'key') assertKeyPath(state.keyPath.value)
  })
  form.onSaved((host) => saveChanged(service, state, host.id))
  if (id !== null) void readSaved(service, state, id)
  const { method, keyPath, ready, failure } = state
  return { method, keyPath, ready, failure }
}
