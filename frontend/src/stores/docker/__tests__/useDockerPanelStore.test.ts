import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { useChatPanelStore } from '../../window/useChatPanelStore'
import { useDockerPanelStore } from '../useDockerPanelStore'

beforeEach(() => setActivePinia(createPinia()))

test('the panel and the chat take the place of each other', () => {
  const docker = useDockerPanelStore()
  const chat = useChatPanelStore()
  chat.toggle()
  docker.toggle()
  expect([docker.isOpen, chat.isOpen]).toEqual([true, false])
  chat.show()
  expect([docker.isOpen, chat.isOpen]).toEqual([false, true])
  docker.toggle()
  docker.close()
  expect([docker.isOpen, chat.isOpen]).toEqual([false, false])
})
