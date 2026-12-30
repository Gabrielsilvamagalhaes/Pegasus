import { enableAutoUnmount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, expect, test } from 'vitest'
import { FakeDictationPreferencesStorage } from '../../../services/dictation/__tests__/FakeDictationPreferencesStorage'
import {
  FakeDictationService,
  readyModel,
  speechModel,
} from '../../../services/dictation/__tests__/FakeDictationService'
import { useDictationPreferencesStore } from '../../../stores/dictation/useDictationPreferencesStore'
import { useSettingsStore } from '../../../stores/settings/useSettingsStore'
import { useChatPanelStore } from '../../../stores/window/useChatPanelStore'
import { chatServices, mountChat } from '../../chat/__tests__/mountChat'

beforeEach(() => {
  document.body.innerHTML = ''
  setActivePinia(createPinia())
})
enableAutoUnmount(afterEach)

async function mountVoiceChat(dictation = new FakeDictationService()) {
  useDictationPreferencesStore().keepIn(new FakeDictationPreferencesStorage())
  const chat = await mountChat({ ...chatServices(), dictation })
  const click = async (name: string) => {
    await chat.wrapper.get(`[name=${name}]`).trigger('click')
    await flushPromises()
  }
  const named = (name: string) => chat.wrapper.find(`[name=${name}]`)
  return { ...chat, dictation, click, named }
}

test('has a microphone only while a model is here', async () => {
  const { dictation, named } = await mountVoiceChat(new FakeDictationService([speechModel()]))
  expect(named('start-dictation').exists()).toBe(false)
  dictation.become({ models: [readyModel()] })
  await flushPromises()
  expect(named('start-dictation').exists()).toBe(true)
})

test('joins what was said to the draft, and never sends it', async () => {
  const { dictation, chat, field, click, named, wrapper } = await mountVoiceChat()
  dictation.said = 'is port 5422 open on web-prod-1?'
  await field().setValue('Tell me:')
  await click('start-dictation')
  expect(document.activeElement).toBe(named('finish-dictation').element)
  expect(field().isVisible()).toBe(false)
  dictation.hear(1)
  await flushPromises()
  expect(wrapper.get('.meter').attributes('style')).toContain('--voice: 1.00')
  await click('finish-dictation')
  expect(field().element.value).toBe('Tell me: is port 5422 open on web-prod-1?')
  expect(document.activeElement).toBe(field().element)
  expect(chat.sent).toEqual([])
  expect(dictation.calls).toEqual(['start', 'finish pt'])
})

test('selects a word to check, and forgets the words once the message is sent', async () => {
  const { dictation, field, click, wrapper } = await mountVoiceChat()
  dictation.said = 'open port 5422'
  await click('start-dictation')
  await click('finish-dictation')
  expect(wrapper.text()).toContain('Check before you send:')
  await click('dictated-word')
  expect([field().element.selectionStart, field().element.selectionEnd]).toEqual([10, 14])
  await field().trigger('keydown', { key: 'Enter' })
  await flushPromises()
  expect(wrapper.text()).not.toContain('Check before you send:')
})

test('shows the chosen animation', async () => {
  const { click, wrapper } = await mountVoiceChat()
  useDictationPreferencesStore().change({ animation: 'bars' })
  await click('start-dictation')
  expect(wrapper.get('[data-animation]').attributes('data-animation')).toBe('bars')
})

test('ends with Escape and leaves the draft alone', async () => {
  const { dictation, field, click, wrapper } = await mountVoiceChat()
  await field().setValue('typed')
  await click('start-dictation')
  await wrapper.get('.dictation').trigger('keydown', { key: 'Escape' })
  await flushPromises()
  expect(field().element.value).toBe('typed')
  expect(document.activeElement).toBe(field().element)
  expect(dictation.calls).toEqual(['start', 'cancel'])
})

test('says why there is no text, and tries again', async () => {
  const { dictation, click, wrapper } = await mountVoiceChat()
  dictation.failures.finish = new Error('', {
    cause: { code: 'dictation.heard_nothing', detail: '' },
  })
  await click('start-dictation')
  await click('finish-dictation')
  expect(wrapper.get('.dictation [role=alert]').text()).toBe('Pegasus heard nothing.')
  await click('retry-dictation')
  expect(wrapper.get('.dictation').text()).toContain('Listening')
})

test('says how long a slow computer takes', async () => {
  const slow = new FakeDictationService([readyModel({ phraseMilliseconds: 18_000 })])
  const { dictation, click, wrapper } = await mountVoiceChat(slow)
  await click('start-dictation')
  dictation.hold = new Promise(() => {})
  await click('finish-dictation')
  expect(wrapper.get('.dictation').text()).toContain('About 18 seconds on this computer')
  // Escape still reaches the panel, though the button that had the focus is gone.
  expect(document.activeElement).toBe(wrapper.get('.dictation').element)
})

test('turns the microphone off when the chat closes', async () => {
  const { dictation, click, wrapper } = await mountVoiceChat()
  await click('start-dictation')
  wrapper.unmount()
  expect(dictation.calls).toEqual(['start', 'cancel'])
})

test('writes the words while the user speaks, and marks the last one as a guess', async () => {
  const { dictation, field, click, named, wrapper } = await mountVoiceChat()
  dictation.heardSoFar = 'git pull'
  await click('start-dictation')
  const words = () => wrapper.findAll('.word').map((word) => [word.text(), word.classes('guess')])
  expect(words()).toEqual([
    ['git', false],
    ['pull', true],
  ])
  dictation.hold = new Promise(() => {})
  await click('finish-dictation')
  expect(words()).toEqual([
    ['git', false],
    ['pull', false],
  ])
  expect(wrapper.get('.dictation [role=status]').text()).toBe('Checking the text')
  expect(named('finish-dictation').attributes('aria-disabled')).toBe('true')
  expect(field().element.value).toBe('')
})

test('invites to speak, and without a graphics card shows no words', async () => {
  const { click, wrapper } = await mountVoiceChat()
  await click('start-dictation')
  expect(wrapper.get('.dictation').text()).toContain('Your words appear here')
  wrapper.unmount()
  setActivePinia(createPinia())
  const plain = await mountVoiceChat(
    new FakeDictationService([readyModel()], { hasGraphicsCard: false }),
  )
  await plain.click('start-dictation')
  expect(plain.wrapper.get('.dictation').text()).not.toContain('Your words appear here')
})

test('starts and finishes with the keys', async () => {
  const { dictation, field, wrapper } = await mountVoiceChat()
  expect(wrapper.get('[name=start-dictation]').attributes('title')).toBe('Dictate (Ctrl+Shift+M)')
  useChatPanelStore().dictate()
  await flushPromises()
  expect(wrapper.get('.dictation').text()).toContain('Listening')
  useChatPanelStore().dictate()
  await flushPromises()
  expect(field().element.value).toBe('git pull')
  expect(dictation.calls).toEqual(['start', 'finish pt'])
})

test('starts in a chat that the keys open', async () => {
  useChatPanelStore().dictate()
  const { dictation } = await mountVoiceChat()
  expect(dictation.calls).toEqual(['start'])
  expect(useChatPanelStore().isDictationWanted).toBe(false)
})

test('leads to the models when there is none', async () => {
  const { dictation } = await mountVoiceChat(new FakeDictationService([speechModel()]))
  useChatPanelStore().dictate()
  await flushPromises()
  expect([useSettingsStore().isOpen, useSettingsStore().tab]).toEqual([true, 'preferences'])
  expect(dictation.calls).toEqual([])
})
