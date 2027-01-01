import { flushPromises, type VueWrapper } from '@vue/test-utils'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeHostService } from '../../../services/hosts/__tests__/FakeHostService'
import { savedHosts } from '../../../services/hosts/__tests__/hostFixtures'
import type { Host } from '../../../types/hosts/host'
import { type MountedHosts, mountHosts } from '../../hosts/__tests__/mountHosts'
import HostWorkspaceLayer from '../../hosts/HostWorkspaceLayer.vue'

const field = '.connect [name=server]'

/** What the start screen shows at first: the saved hosts, or why there are none. */
export interface StartScreenOptions {
  hosts?: Host[]
  failure?: Error
}

/** The window on the start screen, and how to use its search field. */
export interface MountedStartScreen extends MountedHosts {
  type(text: string): Promise<void>
  press(key: string): Promise<void>
}

/** Mounts the window with its tabs, over fakes, where no tab is open yet. */
export async function mountStartScreen({
  hosts = savedHosts(),
  failure,
}: StartScreenOptions = {}): Promise<MountedStartScreen> {
  const service = new FakeHostService(hosts)
  service.error = failure ?? null
  const translations = createTranslations()
  const mounted = await mountHosts(undefined, HostWorkspaceLayer, true, translations, service)
  return {
    ...mounted,
    type: (text) => mounted.wrapper.get(field).setValue(text),
    press: async (key) => {
      await mounted.wrapper.get(field).trigger('keydown', { key })
      await flushPromises()
    },
  }
}

/** The ids of the hosts on the cards, in their order. */
export function hostKeysOf(wrapper: VueWrapper): (string | undefined)[] {
  return wrapper.findAll('[data-card]').map((card) => card.attributes('data-card'))
}
