import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, it } from 'vitest'
import { attachedFile, attachedImage } from '../../../services/chat/__tests__/FakeAttachmentService'
import { useChatAttachmentStore } from '../useChatAttachmentStore'

beforeEach(() => setActivePinia(createPinia()))

it('keeps the files of each agent apart', () => {
  const store = useChatAttachmentStore()
  store.put(1, { files: [attachedFile()], refusals: [] })
  store.put(1, { files: [attachedImage()], refusals: [{ name: 'k', reason: 'secret', size: 0 }] })
  expect(store.trayOf(1).files.map(({ id }) => id)).toEqual(['log', 'shot'])
  expect(store.trayOf(2)).toEqual({ files: [], refusals: [] })
  store.takeOff(1, ['log'])
  store.forgetRefusals(1)
  expect(store.trayOf(1)).toEqual({ files: [attachedImage()], refusals: [] })
})

it('keeps the picture of a sent image, and only the latest ones', () => {
  const store = useChatAttachmentStore()
  store.put(1, { files: [attachedImage(), attachedFile()], refusals: [] })
  store.takeOff(1, ['shot'])
  expect(store.pictureOf('shot')).toBe(attachedImage().preview)
  expect(store.pictureOf('log')).toBe('')
  const later = Array.from({ length: 40 }, (_, index) => attachedImage({ id: `${index}` }))
  store.put(1, { files: later, refusals: [] })
  expect(store.pictureOf('shot')).toBe('')
  expect(store.pictureOf('0')).not.toBe('')
  store.forgetPicture('0')
  expect(store.pictureOf('0')).toBe('')
})

it('puts files back with their pictures, before those of the next message', () => {
  const store = useChatAttachmentStore()
  store.put(1, { files: [attachedImage()], refusals: [] })
  store.takeOff(1, ['shot'])
  store.put(1, { files: [attachedFile()], refusals: [] })
  const { preview, ...sent } = attachedImage()
  store.putBack(1, [sent])
  expect(store.trayOf(1).files).toEqual([{ ...sent, preview }, attachedFile()])
})
