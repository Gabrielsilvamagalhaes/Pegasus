import { mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { serverRegion } from '../../../services/monitoring/__tests__/FakeMonitoringService'
import { FakeLinkOpener } from '../../../services/window/__tests__/FakeLinkOpener'
import { linkOpenerKey } from '../../../services/window/linkOpener'
import type { ServerRegion } from '../../../types/monitoring/monitoring'
import RegionLine from '../RegionLine.vue'

function mountLine(over: Partial<ServerRegion>) {
  const links = new FakeLinkOpener()
  const wrapper = mount(RegionLine, {
    props: { region: serverRegion(over) },
    global: { plugins: [createTranslations()], provide: { [linkOpenerKey as symbol]: links } },
  })
  return { wrapper, links }
}

test.each<[Partial<ServerRegion>, string]>([
  [
    { city: 'Falkenstein', country: 'DE', provider: 'Hetzner', code: 'fsn1' },
    'Falkenstein, Germany (Hetzner, fsn1)',
  ],
  [{ city: '', country: 'IE', provider: 'AWS', code: 'eu-west-1' }, 'Ireland (AWS, eu-west-1)'],
  [{ city: 'Singapore', country: 'SG', provider: 'Vultr', code: 'sgp' }, 'Singapore (Vultr, sgp)'],
  [{ code: 'br-ne1' }, 'br-ne1'],
  [{}, 'Region unknown'],
])('names %o', (region, words) => {
  expect(mountLine(region).wrapper.text()).toBe(words)
})

test('an estimate says so and leads to where it comes from', async () => {
  const { wrapper, links } = mountLine({ country: 'BR', isEstimate: true })
  expect(wrapper.text()).toBe('Brazil, estimated from its IP address by DB-IP')
  await wrapper.get('a').trigger('click')
  expect(links.opened).toEqual(['https://db-ip.com'])
})
