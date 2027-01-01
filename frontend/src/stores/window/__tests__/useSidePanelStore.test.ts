import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { useDockerPanelStore } from '../../docker/useDockerPanelStore'
import { useSystemdPanelStore } from '../../systemd/useSystemdPanelStore'
import { useChatPanelStore } from '../useChatPanelStore'
import { useSidePanelStore } from '../useSidePanelStore'

beforeEach(() => setActivePinia(createPinia()))

test('the panels take the place of each other', () => {
  const [chat, docker, services] = [
    useChatPanelStore(),
    useDockerPanelStore(),
    useSystemdPanelStore(),
  ]
  const open = () => [chat.isOpen, docker.isOpen, services.isOpen]
  chat.toggle()
  services.toggle()
  expect(open()).toEqual([false, false, true])
  docker.toggle()
  expect(open()).toEqual([false, true, false])
  // One that is closed already leaves the place to the other.
  services.close()
  chat.isOpen = false
  expect(useSidePanelStore().shown).toBe('docker')
  chat.dictate()
  expect(open()).toEqual([true, false, false])
})
