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

function typedIn({ method, keyPath }: AuthenticationState): HostAuthentication {
  const isKey = method.value === 'key'
  return { method: method.value, keyPath: isKey ? keyPath.value.trim() : '' }
}

/** Refuses while the saved value is unknown: the test would try another login. */
function describeTyped(state: AuthenticationState): { authentication: HostAuthentication } {
  if (!state.ready.value) {
    const detail = 'the authentication of this host was not read yet; expected its saved method'
    const cause = state.failure.value ?? { code: 'keyauth.storage', detail, params: {} }
    throw new Error(detail, { cause })
  }
  return { authentication: typedIn(state) }
}

async function saveChanged(
  service: KeyAuthService,
  state: AuthenticationState,
  id: HostId,
): Promise<void> {
  const wanted = typedIn(state)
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
  form.describeLogin(() => describeTyped(state))
  if (id !== null) void readSaved(service, state, id)
  const { method, keyPath, ready, failure } = state
  return { method, keyPath, ready, failure }
}
