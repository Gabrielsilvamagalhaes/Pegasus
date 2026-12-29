import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import {
  FakeFileIconSet,
  FakeFileIconStorage,
} from '../../../services/files/__tests__/FakeFileIcons'
import { fileIconSetKey } from '../../../services/files/icons/fileIconSet'
import { fileIconStorageKey } from '../../../services/files/icons/fileIconStorage'
import { FakeThemeStorage } from '../../../services/themes/__tests__/FakeThemeStorage'
import { useFileIconStore } from '../../../stores/files/useFileIconStore'
import { useThemeStore } from '../../../stores/themes/useThemeStore'
import type { FileKind } from '../../../types/files/files'
import { iconShapes } from '../../icons/iconShapes'
import FileKindIcon from '../FileKindIcon.vue'

beforeEach(() => setActivePinia(createPinia()))

async function mountIcon(
  props: { name: string; kind?: FileKind; isUnfolded?: boolean },
  icons = new FakeFileIconSet(),
) {
  const storage = new FakeFileIconStorage()
  const provide = {
    [fileIconSetKey as symbol]: icons.load,
    [fileIconStorageKey as symbol]: storage,
  }
  const wrapper = mount(FileKindIcon, { props, global: { provide } })
  await flushPromises()
  const address = () => wrapper.find('img').attributes('src')
  return { storage, wrapper, address }
}

test('shows the icon in color for the entry and the theme', async () => {
  const { wrapper, address } = await mountIcon({ name: 'src', kind: 'folder', isUnfolded: true })
  expect(address()).toBe('icon:folder/src/open')
  useThemeStore().choose(new FakeThemeStorage(), 'pegasus-light')
  await wrapper.setProps({ isUnfolded: false })
  expect(address()).toBe('icon:folder/src/light')
})

test('shows line icons once they are chosen', async () => {
  const { storage, wrapper } = await mountIcon({ name: 'logs.tar.gz' })
  useFileIconStore().choose(storage, 'simple')
  await flushPromises()
  expect(wrapper.find('img').exists()).toBe(false)
  expect(wrapper.get('path').attributes('d')).toBe(iconShapes.archive)
})

test('shows line icons when those in color do not load', async () => {
  const icons = new FakeFileIconSet()
  icons.failure = new Error('chunk missing')
  const { wrapper } = await mountIcon({ name: 'src', kind: 'folder' }, icons)
  expect(wrapper.get('path').attributes('d')).toBe(iconShapes.folder)
})
