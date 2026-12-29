import { onScopeDispose, type Ref, ref, type ShallowRef, shallowRef, watch } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { DockerService } from '../../services/docker/dockerService'
import type { TerminalSessionId } from '../../types/terminal/terminal'

/** What the panel gives to choose who Docker runs as. */
export interface DockerUserSource {
  sessionId: () => TerminalSessionId
  /** Why Docker could not be read. */
  failure: Ref<CallFailure | null>
  refresh: () => void
}

/** Who Docker can run as in place of the user that is logged in. */
export interface DockerUser {
  /** Empty until somebody is found, and while nobody is needed. */
  offered: Ref<string>
  /** Why the last choice was not kept. */
  refusal: ShallowRef<CallFailure | null>
  /** Runs Docker as `user` from now on, or as the one logged in when empty. */
  use(user: string): Promise<void>
}

/**
 * Looks for another user each time the one logged in may not use Docker.
 *
 * @example const { offered, use } = useDockerUser(service, { sessionId, failure, refresh })
 */
export function useDockerUser(service: DockerService, source: DockerUserSource): DockerUser {
  const offered = ref('')
  const refusal = shallowRef<CallFailure | null>(null)
  let latest = 0

  async function find(failure: CallFailure | null): Promise<void> {
    latest += 1
    const asked = latest
    offered.value = ''
    refusal.value = null
    if (failure?.code !== 'docker.no_permission') return
    // Without an answer the panel still says how to get the permission.
    const found = await service.otherUser(source.sessionId()).catch(() => '')
    if (asked === latest) offered.value = found
  }

  watch(source.failure, find, { immediate: true })
  onScopeDispose(() => {
    latest += 1
  })
  return {
    offered,
    refusal,
    use: async (user) => {
      refusal.value = null
      try {
        await service.useUser(source.sessionId(), user)
        source.refresh()
      } catch (error) {
        refusal.value = readCallFailure(error)
      }
    },
  }
}
