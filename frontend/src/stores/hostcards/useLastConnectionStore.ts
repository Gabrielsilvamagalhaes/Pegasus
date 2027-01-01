import { defineStore } from 'pinia'
import { shallowRef } from 'vue'
import { readCallFailure } from '../../services/callFailure'
import type { LastConnectionService } from '../../services/hostcards/lastConnectionService'
import type { Host, HostId } from '../../types/hosts/host'

/** When the user last connected to each host. */
export interface LastConnectionStore {
  /** In milliseconds since 1970, null for a host never connected to. */
  lastOf(id: HostId): number | null
  /** The hosts never connected to come last, in the order they had. */
  latestFirst(hosts: readonly Host[]): Host[]
  /** Keeps what is known on a failure, which it logs: cards without a date still work. */
  load(service: LastConnectionService): Promise<void>
}

/**
 * The last connections, which order the cards of the start screen. Actions take the
 * service, so nothing here reaches the backend on its own.
 *
 * @example useLastConnectionStore().latestFirst(hosts)
 */
export const useLastConnectionStore = defineStore('lastConnections', (): LastConnectionStore => {
  const times = shallowRef<ReadonlyMap<HostId, number>>(new Map())
  let latest = 0
  const lastOf = (id: HostId) => times.value.get(id) ?? null
  return {
    lastOf,
    latestFirst: (hosts) =>
      [...hosts].sort((one, other) => (lastOf(other.id) ?? 0) - (lastOf(one.id) ?? 0)),
    load: async (service) => {
      latest += 1
      const asked = latest
      try {
        const listed = await service.list()
        if (asked === latest) times.value = new Map(listed.map(({ hostId, at }) => [hostId, at]))
      } catch (error) {
        const { code, detail } = readCallFailure(error)
        console.warn(JSON.stringify({ event: 'last_connections_unread', code, detail }))
      }
    },
  }
})
