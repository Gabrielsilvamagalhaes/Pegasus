import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import {
  FakeUpdateService,
  updateState,
  versionNews,
} from '../../../services/update/__tests__/FakeUpdateService'
import { updateServiceKey } from '../../../services/update/updateService'
import { FakeLinkOpener } from '../../../services/window/__tests__/FakeLinkOpener'
import { linkOpenerKey } from '../../../services/window/linkOpener'
import { useUpdateStore } from '../../../stores/update/useUpdateStore'
import type { UpdateState } from '../../../types/update/update'
import UpdateDialog from '../UpdateDialog.vue'
import UpdateSection from '../UpdateSection.vue'
import UpdateToast from '../UpdateToast.vue'

let unmount = () => {}
beforeEach(() => setActivePinia(createPinia()))
afterEach(() => unmount())

async function mountNews(changes: Partial<UpdateState>) {
  const links = new FakeLinkOpener()
  const wrapper = mount(UpdateSection, {
    attachTo: document.body,
    global: {
      plugins: [createTranslations()],
      provide: {
        [updateServiceKey as symbol]: new FakeUpdateService(updateState(changes)),
        [linkOpenerKey as symbol]: links,
      },
    },
  })
  unmount = () => wrapper.unmount()
  await flushPromises()
  const toast = () => wrapper.findComponent(UpdateToast)
  const dialog = () => wrapper.findComponent(UpdateDialog)
  return { links, toast, dialog }
}

const offered: Partial<UpdateState> = {
  available: '0.3.0',
  checked: true,
  news: [
    versionNews('0.3.0', 'new: Attach files', 'fixed: Scroll bars'),
    versionNews('0.2.0', 'new: Themes', 'new: Fonts', 'improved: Tabs'),
  ],
}

test('the offer names the first changes, and the dialog has those of every version', async () => {
  const { toast, dialog } = await mountNews(offered)
  const named = toast()
    .findAll('li')
    .map((line) => line.text())
  expect(named).toEqual(['Attach files', 'Themes', 'Fonts', 'and 2 more changes'])
  await toast().get('[name=toast-news]').trigger('click')
  expect(dialog().text()).toContain('You have 0.1.0, so this is 2 versions of changes')
  expect(
    dialog()
      .findAll('h3, h4')
      .map((heading) => heading.text().split(' ')[0]),
  ).toEqual(['0.3.0', 'New', 'Fixed', '0.2.0', 'New', 'Improved'])
  expect(dialog().text()).toContain('Attach files.')
  expect(dialog().find('[name=install-update]').exists()).toBe(true)
})

test('a small toast tells a fix from something new', async () => {
  const { toast } = await mountNews({
    ...offered,
    news: [versionNews('0.3.0', 'fixed: Scroll bars')],
  })
  expect(toast().get('ul').text()).toBe('Fixed: Scroll bars')
})

test('what GitHub sends is never markup', async () => {
  const { toast, dialog } = await mountNews({
    ...offered,
    news: [versionNews('0.3.0', 'new: <img src=x>')],
  })
  expect(toast().find('img').exists()).toBe(false)
  await toast().get('[name=toast-news]').trigger('click')
  expect(dialog().find('img').exists()).toBe(false)
  expect(dialog().text()).toContain('<img src=x>')
})

test('a version without a text leads to its page on GitHub', async () => {
  const { links, toast, dialog } = await mountNews({ ...offered, news: [] })
  const page = 'https://github.com/Gabrielsilvamagalhaes/Pegasus/releases/tag/v0.3.0'
  expect(toast().find('ul').exists()).toBe(false)
  await toast().get('[name=toast-news]').trigger('click')
  expect(dialog().exists()).toBe(false)
  expect(links.opened).toEqual([page])
  useUpdateStore().isReading = true
  await flushPromises()
  await dialog().get('[name=open-release-page]').trigger('click')
  expect(links.opened).toEqual([page, page])
})

test('the new version tells once what it brought', async () => {
  const { toast, dialog } = await mountNews({
    updated: true,
    previous: '0.0.9',
    news: [versionNews('0.1.0', 'new: Themes')],
  })
  expect(toast().text()).toContain('Pegasus was updated to 0.1.0')
  expect(toast().text()).toContain('You had 0.0.9.')
  await toast().get('[name=toast-news]').trigger('click')
  expect(dialog().text()).toContain('Themes')
  await dialog().get('[name=close-update]').trigger('click')
  expect(dialog().exists()).toBe(false)
  expect(toast().find('section').exists()).toBe(false)
})
