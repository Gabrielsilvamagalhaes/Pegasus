import { defineStore } from 'pinia'
import { type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { HostIconService } from '../../services/hosticons/hostIconService'
import { automaticIcon, type HostIcon, type ShownHostIcon } from '../../types/hosticons/hostIcon'
import type { HostId } from '../../types/hosts/host'

const unknownIcon: ShownHostIcon = { icon: automaticIcon, system: '' }

/** The icons of the hosts and the calls that change them. */
export interface HostIconState {
  icons: ShallowRef<ReadonlyMap<HostId, ShownHostIcon>>
  /** The icon of a host, the automatic one until the icons are read. */
  iconOf(id: HostId | null): ShownHostIcon
  /** Keeps what is known on a failure, which it logs: a list without icons still works. */
  load(service: HostIconService): Promise<void>
  /** Rejects so the form can show why. */
  save(service: HostIconService, id: HostId, icon: HostIcon): Promise<void>
}

function logFailure({ code, detail }: CallFailure): void {
  console.warn(JSON.stringify({ event: 'host_icons_unread', code, detail }))
}

/**
 * The icon of every saved host. Actions take the service, so nothing here reaches the
 * backend on its own.
 *
 * @example const { icon, system } = useHostIconStore().iconOf(host.id)
 */
export const useHostIconStore = defineStore('hosticons', (): HostIconState => {
  const icons = shallowRef<ReadonlyMap<HostId, ShownHostIcon>>(new Map())
  let latest = 0

  async function load(service: HostIconService): Promise<void> {
    latest += 1
    const asked = latest
    try {
      const listed = await service.list()
      if (asked === latest) icons.value = new Map(listed.map((shown) => [shown.hostId, shown]))
    } catch (error) {
      logFailure(readCallFailure(error))
    }
  }

  async function save(service: HostIconService, id: HostId, icon: HostIcon): Promise<void> {
    await service.save(id, icon)
    await load(service)
  }

  return { icons, iconOf: (id) => (id && icons.value.get(id)) || unknownIcon, load, save }
})
