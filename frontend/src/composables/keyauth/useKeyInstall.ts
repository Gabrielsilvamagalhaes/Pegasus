import { onScopeDispose, type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { SshKeyService } from '../../services/keyauth/sshKeyService'
import type { HostCandidate } from '../../types/hosttrial/hostTrial'

/** Where a new key is on its way to the server. */
export type KeyInstallState = 'idle' | 'busy' | 'asking' | 'done' | 'failed' | 'refused'

/** Puts one new key on the host of the form. */
export interface KeyInstall {
  state: Ref<KeyInstallState>
  /** Why the last try failed. While `asking` it is null for the first question. */
  failure: ShallowRef<CallFailure | null>
  /** Goes with the password that was typed for this, or without one as the host logs in. */
  start(password?: string): Promise<void>
}

/** What each failure leads to. The others are `failed`. */
const statesAfter: Record<string, KeyInstallState> = {
  'keyauth.install_password': 'asking',
  'keyauth.install_login': 'asking',
  'keyauth.install_refused': 'refused',
}

/**
 * Puts the key at `path` on the host that `candidate` has right now. Leaving the
 * dialog stops it.
 *
 * @example const { state, start } = useKeyInstall(service, made.path, subject.candidate)
 */
export function useKeyInstall(
  service: SshKeyService,
  path: string,
  candidate: () => HostCandidate,
): KeyInstall {
  const state = ref<KeyInstallState>('idle')
  const failure = shallowRef<CallFailure | null>(null)
  const leaving = new AbortController()

  function stopAt(found: CallFailure): void {
    state.value = statesAfter[found.code] ?? 'failed'
    failure.value = found.code === 'keyauth.install_password' ? null : found
  }

  async function start(password = ''): Promise<void> {
    if (state.value === 'busy') return
    state.value = 'busy'
    failure.value = null
    try {
      const host = candidate()
      await service.putOnHost(
        path,
        { ...host, password: password || host.password },
        leaving.signal,
      )
      state.value = 'done'
    } catch (error) {
      stopAt(readCallFailure(error))
    }
  }

  onScopeDispose(() => leaving.abort())
  return { state, failure, start }
}
