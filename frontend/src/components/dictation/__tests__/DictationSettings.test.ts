import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, test } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeDictationPreferencesStorage } from '../../../services/dictation/__tests__/FakeDictationPreferencesStorage'
import {
  FakeDictationService,
  readyModel,
  speechModel,
} from '../../../services/dictation/__tests__/FakeDictationService'
import { dictationPreferencesStorageKey } from '../../../services/dictation/dictationPreferencesStorage'
import DictationSettings from '../DictationSettings.vue'

beforeEach(() => setActivePinia(createPinia()))

async function mountSettings(service: FakeDictationService) {
  const storage = new FakeDictationPreferencesStorage()
  const wrapper = mount(DictationSettings, {
    props: { service },
    global: {
      plugins: [createTranslations()],
      provide: { [dictationPreferencesStorageKey as symbol]: storage },
    },
  })
  await flushPromises()
  const click = async (name: string) => {
    await wrapper.get(`[name=${name}]`).trigger('click')
    await flushPromises()
  }
  return { wrapper, storage, click }
}

test('names the model that will be downloaded, and follows the download', async () => {
  const service = new FakeDictationService([speechModel()])
  const { wrapper, click } = await mountSettings(service)
  for (const text of ['Whisper large-v3-turbo', 'Speech to text', 'q5_0', '574 MB to download']) {
    expect(wrapper.text()).toContain(text)
  }
  expect(wrapper.find('[name=dictation-language]').exists()).toBe(false)
  await click('download-speech-model')
  service.become({ models: [speechModel({ phase: 'downloading', receivedBytes: 212_400_000 })] })
  await flushPromises()
  expect(wrapper.text()).toContain('Downloading: 212 of 574 MB')
  expect(wrapper.get('[role=progressbar]').attributes('aria-valuenow')).toBe('37')
  await click('cancel-speech-model')
  expect(service.calls).toEqual(['download turbo', 'cancelDownload turbo'])
})

test('shows the measured speed of a model that is ready, and removes it', async () => {
  const service = new FakeDictationService()
  const { wrapper, click } = await mountSettings(service)
  expect(wrapper.text()).toContain('A short phrase takes about 2 seconds on this computer.')
  expect(wrapper.text()).toContain('In use')
  expect(wrapper.find('[name=use-speech-model]').exists()).toBe(false)
  await click('remove-speech-model')
  expect(service.calls).toEqual(['remove turbo'])
})

test('lets another model that is here be used', async () => {
  const other = readyModel({ id: 'other', name: 'Other', isInUse: false })
  const service = new FakeDictationService([readyModel(), other])
  const { wrapper, click } = await mountSettings(service)
  expect(wrapper.findAll('li')).toHaveLength(2)
  await click('use-speech-model')
  expect(service.calls).toEqual(['use other'])
})

test('goes on with a download that was dropped', async () => {
  const failure = { code: 'dictation.dropped', detail: 'reset', params: { received: '212' } }
  const partial = speechModel({ phase: 'partial', receivedBytes: 212_400_000, failure })
  const { wrapper } = await mountSettings(new FakeDictationService([partial]))
  expect(wrapper.get('.failure').text()).toBe('The connection dropped at 212 MB.')
  expect(wrapper.get('[name=download-speech-model]').text()).toBe('Continue')
})

test('says how much space is missing', async () => {
  const failure = {
    code: 'dictation.no_space',
    detail: '',
    params: { needed: '574', free: '310' },
  }
  const { wrapper } = await mountSettings(new FakeDictationService([speechModel({ failure })]))
  expect(wrapper.text()).toContain('Needs 574 MB. This disk has 310 MB free.')
  expect(wrapper.get('[name=download-speech-model]').text()).toBe('Try again')
})

test('warns before the download of a model that needs a graphics card', async () => {
  const nano = { id: 'nano', name: 'Cohere', engine: 'transcribe.cpp' }
  const service = new FakeDictationService([speechModel({ isSlow: true }), speechModel(nano)])
  const { wrapper } = await mountSettings(service)
  const rows = () => wrapper.findAll('li').map((row) => row.text())
  expect(rows()[0]).toContain('Pegasus found no graphics card it can use')
  expect(rows()[0]).toContain('Download anyway')
  expect(rows()[1]).toContain('does not need the graphics card')
  expect(rows()[1]).not.toContain('Download anyway')
  service.become({ models: [readyModel({ isSlow: true, phraseMilliseconds: 18_200 })] })
  await flushPromises()
  expect(rows()[0]).toContain('Slow here: a short phrase takes about 18 seconds.')
})

test('offers the languages of the model in use', async () => {
  const { wrapper } = await mountSettings(
    new FakeDictationService([
      readyModel({ isInUse: false }),
      readyModel({ id: 'nano', languages: ['pt', 'vi'] }),
    ]),
  )
  const names = wrapper.findAll('[name=dictation-language] option').map((option) => option.text())
  expect(names).toEqual(['Portuguese', 'Vietnamese'])
})

test('keeps the language and the animation', async () => {
  const { wrapper, storage, click } = await mountSettings(new FakeDictationService())
  const language = wrapper.get<HTMLSelectElement>('[name=dictation-language]')
  expect(language.element.selectedOptions[0]?.text).toBe('Portuguese')
  await language.setValue('es')
  expect(wrapper.get('[data-animation]').attributes('data-animation')).toBe('wave')
  await click('voice-bars')
  expect(wrapper.get('[data-animation]').attributes('data-animation')).toBe('bars')
  expect(wrapper.get('[name=voice-bars]').attributes('aria-pressed')).toBe('true')
  expect(storage.saved).toEqual({ language: 'es', animation: 'bars' })
})

test('says when this build has no engine', async () => {
  const service = new FakeDictationService([speechModel()], { isInstalled: false })
  const { wrapper } = await mountSettings(service)
  expect(wrapper.text()).toContain('came without the program')
  expect(wrapper.find('li').exists()).toBe(false)
})
