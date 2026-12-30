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

test('writes what was said into the message, and never sends it', async () => {
  const { dictation, chat, field, click, named, wrapper } = await mountVoiceChat()
  dictation.said = 'is port 5422 open on web-prod-1?'
  await field().setValue('Tell me:')
  await click('start-dictation')
  expect(document.activeElement).toBe(named('finish-dictation').element)
  expect(field().isVisible()).toBe(false)
  expect(wrapper.get('.forming').text()).toContain('Tell me:')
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
  await wrapper.get('[name=finish-dictation]').trigger('keydown', { key: 'Escape' })
  await flushPromises()
  expect(field().element.value).toBe('typed')
  expect(document.activeElement).toBe(field().element)
  expect(dictation.calls).toEqual(['start', 'cancel'])
})

test('says why there is no text, and tries again', async () => {
  const { dictation, click, named, wrapper } = await mountVoiceChat()
  dictation.failures.finish = new Error('', {
    cause: { code: 'dictation.heard_nothing', detail: '' },
  })
  await click('start-dictation')
  await click('finish-dictation')
  expect(wrapper.get('[role=alert]').text()).toBe('Pegasus heard nothing.')
  await click('retry-dictation')
  expect(wrapper.find('[role=alert]').exists()).toBe(false)
  expect(named('finish-dictation').exists()).toBe(true)
})

test('says how long a slow computer takes, and lets the user drop it', async () => {
  const slow = new FakeDictationService([readyModel({ phraseMilliseconds: 18_000 })])
  const { dictation, click, field, wrapper } = await mountVoiceChat(slow)
  await click('start-dictation')
  expect(wrapper.get('.forming').text()).toContain('Your words appear when you finish.')
  dictation.hold = new Promise(() => {})
  await click('finish-dictation')
  expect(wrapper.text()).toContain('About 18 seconds on this computer')
  expect(document.activeElement).toBe(field().element)
  await click('cancel-dictation')
  expect(wrapper.text()).not.toContain('About 18 seconds')
  expect(dictation.calls).toEqual(['start', 'finish pt', 'cancel'])
})

test('turns the microphone off when the chat closes', async () => {
  const { dictation, click, wrapper } = await mountVoiceChat()
  await click('start-dictation')
  wrapper.unmount()
  expect(dictation.calls).toEqual(['start', 'cancel'])
})

/** Holds the final text back until `release` is called. */
function holdFinalText(dictation: FakeDictationService) {
  let release = () => {}
  dictation.hold = new Promise((resolve) => {
    release = resolve
  })
  return async () => {
    release()
    await flushPromises()
  }
}

test('forms the words in the field, and marks the last one as a guess', async () => {
  const { dictation, click, wrapper } = await mountVoiceChat()
  await click('start-dictation')
  expect(wrapper.get('.forming').text()).toBe('Speak now')
  await click('finish-dictation')
  dictation.heardSoFar = 'git pull'
  await click('start-dictation')
  expect(wrapper.findAll('.word').map((word) => [word.text(), word.classes('guess')])).toEqual([
    ['git', false],
    ['pull', true],
  ])
})

test('frees the field at once, and corrects the text in it later', async () => {
  const { dictation, field, click, wrapper } = await mountVoiceChat()
  dictation.heardSoFar = 'git pool'
  dictation.said = 'git pull on prod-01'
  await click('start-dictation')
  const release = holdFinalText(dictation)
  await click('finish-dictation')
  expect([field().element.value, field().isVisible()]).toEqual(['git pool', true])
  await field().setValue('git pool, please')
  await release()
  expect(field().element.value).toBe('git pull on prod-01, please')
  expect(wrapper.findAll('mark').map((mark) => mark.text())).toEqual(['pull', 'on', 'prod-01'])
})

test('sends what is there without waiting for a better text', async () => {
  const { dictation, chat, field, click } = await mountVoiceChat()
  dictation.heardSoFar = 'git pull'
  await click('start-dictation')
  const release = holdFinalText(dictation)
  await click('finish-dictation')
  await field().trigger('keydown', { key: 'Enter' })
  await release()
  expect(chat.sent.map(({ text }) => text)).toEqual(['git pull'])
  expect(field().element.value).toBe('')
  expect(dictation.calls).toEqual(['start', 'finish pt', 'cancel'])
})

test('sends everything that was said when the user sends while speaking', async () => {
  const { dictation, chat, field, click } = await mountVoiceChat()
  dictation.heardSoFar = 'git'
  dictation.said = 'git pull'
  await field().setValue('Run')
  await click('start-dictation')
  const release = holdFinalText(dictation)
  await click('chat-send')
  await click('chat-send')
  expect(chat.sent).toEqual([])
  await release()
  expect(chat.sent.map(({ text }) => text)).toEqual(['Run git pull'])
  expect(dictation.calls).toEqual(['start', 'finish pt'])
})

test('sends nothing when the last words could not be written', async () => {
  const { dictation, chat, field, click, wrapper } = await mountVoiceChat()
  dictation.heardSoFar = 'git pull'
  dictation.failures.finish = new Error('no memory')
  await click('start-dictation')
  await click('chat-send')
  expect(chat.sent).toEqual([])
  expect(field().element.value).toBe('git pull')
  expect(wrapper.find('[role=alert]').exists()).toBe(true)
})

test('starts and finishes with the keys', async () => {
  const { dictation, field, wrapper } = await mountVoiceChat()
  expect(wrapper.get('[name=start-dictation]').attributes('title')).toBe('Dictate (Ctrl+Shift+M)')
  useChatPanelStore().dictate()
  await flushPromises()
  expect(wrapper.get('[name=finish-dictation]').attributes('title')).toBe('Finish (Ctrl+Shift+M)')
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
