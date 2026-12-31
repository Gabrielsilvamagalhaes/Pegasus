import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import {
  attachedFile,
  attachedImage,
  FakeAttachmentService,
} from '../../../services/chat/__tests__/FakeAttachmentService'
import { chatAttachment, chatItem } from '../../../services/chat/__tests__/FakeChatService'
import { clipboardData, screenshot } from '../../../services/chat/__tests__/fakeClipboardData'
import { chatServices, mountChat } from './mountChat'

beforeEach(() => {
  document.body.innerHTML = ''
  setActivePinia(createPinia())
})

async function mountWithFiles(outcome: Partial<FakeAttachmentService['outcome']> = {}) {
  const attachments = new FakeAttachmentService()
  attachments.outcome = { files: [], refusals: [], ...outcome }
  const chat = await mountChat({ ...chatServices(), attachments })
  const pick = async () => {
    await chat.wrapper.get('[name=attach-files]').trigger('click')
    await flushPromises()
  }
  return { ...chat, attachments, pick }
}

describe('files of a message', () => {
  it('are chosen, shown and sent without a text', async () => {
    const { wrapper, chat, attachments, pick } = await mountWithFiles({
      files: [attachedImage(), attachedFile()],
    })
    const send = wrapper.get('[name=chat-send]')
    expect(send.attributes('aria-disabled')).toBe('true')
    await pick()
    const tray = wrapper.get('[aria-label="Attached to this message"]')
    expect(tray.find('img').attributes('src')).toBe(attachedImage().preview)
    expect(tray.text()).toContain('app.log')
    expect(tray.text()).toContain('Text · 2.0 KB')
    await send.trigger('click')
    await flushPromises()
    expect(chat.sent).toMatchObject([{ text: '', attachments: ['shot', 'log'] }])
    expect(wrapper.find('[aria-label="Attached to this message"]').exists()).toBe(false)
    expect(wrapper.get('[aria-label="Files of this message"]').find('img').exists()).toBe(true)
    await pick()
    expect(attachments.calls).toEqual(['choose []', 'choose []'])
  })

  it('stay when the message was not sent, and can be taken off', async () => {
    const { wrapper, field, write, chat, attachments, pick } = await mountWithFiles({
      files: [attachedFile()],
    })
    await pick()
    chat.error = new Error('no', { cause: { code: 'chat.attachment_gone', detail: '' } })
    await write('look')
    expect(wrapper.get('.failure').text()).toContain('no longer here')
    await wrapper.get('[aria-label="Remove app.log"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[aria-label="Attached to this message"]').exists()).toBe(false)
    expect(attachments.calls.at(-1)).toBe('remove log')
    expect(document.activeElement).toBe(field().element)
  })

  it('come from the clipboard, and hold the message until they are there', async () => {
    const { field, write, chat, attachments } = await mountWithFiles({ files: [attachedImage()] })
    const pasted = clipboardData([screenshot()])
    await field().setValue('What is this?')
    await field().trigger('paste', { clipboardData: pasted })
    await write('What is this?')
    expect(chat.sent).toEqual([])
    // The image is read in tasks of its own, which took over 20 ms on a busy CI runner (#117).
    const calls = [`paste Pasted image=${btoa('png')} []`]
    await expect.poll(() => attachments.calls).toEqual(calls)
    await flushPromises()
    await write('What is this?')
    expect(chat.sent).toMatchObject([{ text: 'What is this?', attachments: ['shot'] }])
  })

  it('come from the clipboard where the page cannot see them', async () => {
    const { field, attachments } = await mountWithFiles()
    await field().trigger('paste', { clipboardData: clipboardData([], { 'text/uri-list': '' }) })
    await field().trigger('paste', { clipboardData: clipboardData([]) })
    attachments.images = [screenshot()]
    await field().trigger('paste', { clipboardData: clipboardData([]) })
    const calls = ['copied []', `paste Pasted image=${btoa('png')} []`]
    await expect.poll(() => attachments.calls).toEqual(calls)
  })

  it('leave a paste of text to the field', async () => {
    const { field, attachments } = await mountWithFiles()
    await field().trigger('paste', { clipboardData: clipboardData([], { 'text/plain': 'a' }) })
    await flushPromises()
    expect(attachments.calls).toEqual([])
  })

  it('come from a drop, after what the message has', async () => {
    const { wrapper, attachments, pick } = await mountWithFiles({ files: [attachedFile()] })
    await pick()
    attachments.outcome = { files: [attachedImage()], refusals: [] }
    attachments.drop('d1')
    await flushPromises()
    expect(attachments.calls.at(-1)).toBe('drop d1 [log]')
    expect(wrapper.findAll('[name=remove-attachment]')).toHaveLength(2)
    expect(wrapper.find('[data-file-drop-target]').exists()).toBe(true)
    wrapper.unmount()
    expect(attachments.listeners.size).toBe(0)
  })

  it('say why some were not attached, until the user read it', async () => {
    const refusals = [
      { name: 'id_rsa', reason: 'secret', size: 0 },
      { name: 'big.log', reason: 'text_too_large', size: 18 * 1024 * 1024 },
      ...['c', 'd', 'e'].map((name) => ({ name, reason: 'too_many', size: 0 }) as const),
    ] as const
    const { wrapper, write, pick } = await mountWithFiles({ refusals })
    await pick()
    const notice = wrapper.get('[role=alert]')
    expect(notice.text()).toContain('id_rsa was not attached.')
    expect(notice.text()).toContain('Those never go to the agent.')
    expect(notice.text()).toContain('It has 18.0 MB, and text files can have up to 256 KB.')
    expect(notice.text()).toContain('2 more files were not attached.')
    await wrapper.get('[name=dismiss-refusals]').trigger('click')
    expect(wrapper.find('[role=alert]').exists()).toBe(false)
    await pick()
    await write('look')
    expect(wrapper.find('[role=alert]').exists()).toBe(false)
  })

  it('say when the dialog did not open', async () => {
    const { wrapper, attachments, pick } = await mountWithFiles()
    attachments.error = new Error('no', { cause: { code: 'chat.attach_dialog', detail: 'x' } })
    await pick()
    expect(wrapper.get('[role=alert]').text()).toContain('did not open: x')
  })

  it('are not offered in a window without the service', async () => {
    const { wrapper } = await mountChat()
    expect(wrapper.find('[name=attach-files]').exists()).toBe(false)
  })
})

describe('a sent file', () => {
  it('has a name alone in an earlier chat, and is sent again with a retry', async () => {
    const { wrapper, chat } = await mountWithFiles()
    const attachments = [chatAttachment({ id: 'old', name: 'disk.png', kind: 'image' })]
    chat.change({ failure: { kind: 'offline', detail: '' } }, [
      chatItem({ kind: 'user', attachments }),
    ])
    await flushPromises()
    const sent = wrapper.get('[aria-label="Files of this message"]')
    expect(sent.text()).toContain('disk.png')
    expect(sent.text()).toContain('Image · 1.0 KB')
    expect(sent.find('button').exists()).toBe(false)
    await wrapper.get('[name=retry]').trigger('click')
    await flushPromises()
    expect(chat.sent).toMatchObject([{ text: '', attachments: ['old'] }])
  })

  it('shows large, and the field gets the focus after it', async () => {
    const { wrapper, field, pick } = await mountWithFiles({ files: [attachedImage()] })
    await pick()
    await wrapper.get('[aria-label="Look at disk.png"]').trigger('click')
    const dialog = wrapper.get<HTMLDialogElement>('dialog[aria-label="disk.png"]')
    expect(dialog.element.open).toBe(true)
    expect(dialog.text()).toContain('PNG · 2.0 KB')
    await wrapper.get('[name=close-preview]').trigger('click')
    await flushPromises()
    expect(wrapper.find('dialog[aria-label="disk.png"]').exists()).toBe(false)
    expect(document.activeElement).toBe(field().element)
  })
})
