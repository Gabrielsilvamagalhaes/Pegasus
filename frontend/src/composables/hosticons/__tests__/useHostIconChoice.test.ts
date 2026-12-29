import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { effectScope } from 'vue'
import { FakeHostIconService } from '../../../services/hosticons/__tests__/FakeHostIconService'
import { savedHosts } from '../../../services/hosts/__tests__/hostFixtures'
import { useHostIconStore } from '../../../stores/hosticons/useHostIconStore'
import { useHostStore } from '../../../stores/hosts/useHostStore'
import { automaticIcon } from '../../../types/hosticons/hostIcon'
import type { HostSavedHook } from '../../hosts/useHostForm'
import { useHostIconChoice } from '../useHostIconChoice'
import { useHostIcons } from '../useHostIcons'

const [host] = savedHosts()
if (!host) throw new Error('missing host fixture; expected at least one')

function openChoice(service = new FakeHostIconService()) {
  const hooks: HostSavedHook[] = []
  let changes = 0
  const form = {
    onSaved: (hook: HostSavedHook) => hooks.push(hook),
    noteChange: () => {
      changes += 1
    },
  }
  const choice = useHostIconChoice(service, form, host?.id ?? null)
  const save = async () => {
    for (const hook of hooks) if (host) await hook(host)
  }
  return { choice, service, save, changesNoted: () => changes }
}

beforeEach(() => setActivePinia(createPinia()))

test('a choice is saved with the form, and only then', async () => {
  const { choice, service, save, changesNoted } = openChoice()
  await save()
  expect(service.icons.size).toBe(0)
  choice.useSystem('debian')
  expect(changesNoted()).toBe(1)
  expect(service.icons.size).toBe(0)
  await save()
  expect(service.icons.get(host.id)).toEqual({ ...automaticIcon, kind: 'system', name: 'debian' })
})

test('a tint colors the chosen symbol and the next one', () => {
  const { choice } = openChoice()
  choice.useTint('pink')
  expect(choice.icon.value).toEqual(automaticIcon)
  choice.useSymbol('globe')
  choice.useTint('sand')
  expect(choice.icon.value).toMatchObject({ kind: 'symbol', name: 'globe', tint: 'sand' })
  choice.useAutomatic()
  expect(choice.icon.value).toEqual(automaticIcon)
})

test('an image replaces the icon, and a failure keeps it', async () => {
  const { choice, service } = openChoice()
  await choice.chooseImage()
  expect(choice.icon.value.kind).toBe('automatic')
  service.chosen = 'data:image/png;base64,x'
  await choice.chooseImage()
  expect(choice.icon.value).toMatchObject({ kind: 'image', image: service.chosen })
  service.error = new Error('no dialog')
  await choice.chooseImage()
  expect(choice.icon.value.kind).toBe('image')
  expect(choice.failure.value).not.toBeNull()
})

test('the icons follow the hosts and what a server says', async () => {
  const service = new FakeHostIconService()
  const scope = effectScope()
  scope.run(() => useHostIcons(service))
  const icons = useHostIconStore()
  service.say('a', 'ubuntu')
  await expect.poll(() => icons.iconOf('a').system).toBe('ubuntu')
  service.systems.set('a', 'debian')
  useHostStore().hosts = savedHosts()
  await expect.poll(() => icons.iconOf('a').system).toBe('debian')
  scope.stop()
  service.say('a', 'fedora')
  expect(icons.iconOf('a').system).toBe('debian')
})
