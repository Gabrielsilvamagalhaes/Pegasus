import { expect, test } from 'vitest'
import {
  createWailsDictationService,
  type DictationBindings,
  type DictationEventSource,
  type SentDictationState,
} from '../wailsDictationService'
import { speechModel } from './FakeDictationService'

/** The generated functions, which note what they are called with. */
class FakeDictationBindings implements DictationBindings {
  calls: string[] = []
  sent: SentDictationState = {
    isInstalled: true,
    longestSeconds: 120,
    models: null,
  }
  DictationState = async () => this.sent
  DownloadSpeechModel = async (id: string) => void this.calls.push(`download ${id}`)
  CancelSpeechModelDownload = async (id: string) => void this.calls.push(`cancel ${id}`)
  RemoveSpeechModel = async (id: string) => void this.calls.push(`remove ${id}`)
  UseSpeechModel = async (id: string) => void this.calls.push(`use ${id}`)
  StartDictation = async () => void this.calls.push('start')
  CancelDictation = async () => void this.calls.push('cancel')
  DictationSoFar = async (language: string) => `so far in ${language}`
  FinishDictation = async (language: string) => `said in ${language}`
}

/** Plays the events of the backend. */
class FakeDictationEvents implements DictationEventSource {
  listeners = new Map<string, (event: { data: number }) => void>()
  On(name: string, listener: (event: { data: number }) => void): () => void {
    this.listeners.set(name, listener)
    return () => this.listeners.delete(name)
  }
}

test('reads lists that are null and phases it does not know', async () => {
  const bindings = new FakeDictationBindings()
  const service = createWailsDictationService(bindings, new FakeDictationEvents())
  expect(await service.state()).toMatchObject({ models: [] })
  const failure = { code: 'dictation.dropped', detail: 'reset', params: { received: '212' } }
  bindings.sent = {
    ...bindings.sent,
    models: [
      { ...speechModel(), phase: 'partial', failure },
      {
        ...speechModel(),
        languages: null,
        phase: 'melting',
        failure: { code: 'dictation.unknown', detail: '' },
      },
    ],
  }
  const { models } = await service.state()
  expect(models[0]).toMatchObject({ phase: 'partial', failure })
  expect(models[1]).toMatchObject({ languages: [], phase: 'absent', failure: { params: {} } })
})

test('calls the function of each button', async () => {
  const bindings = new FakeDictationBindings()
  const service = createWailsDictationService(bindings, new FakeDictationEvents())
  await service.download('a')
  await service.cancelDownload('b')
  await service.remove('c')
  await service.use('d')
  await service.start()
  await service.cancel()
  expect(bindings.calls).toEqual(['download a', 'cancel b', 'remove c', 'use d', 'start', 'cancel'])
  expect(await service.soFar('pt')).toBe('so far in pt')
  expect(await service.finish('pt')).toBe('said in pt')
})

test('tells of changes and of how loud the voice is', () => {
  const events = new FakeDictationEvents()
  const service = createWailsDictationService(new FakeDictationBindings(), events)
  const heard: (string | number)[] = []
  service.onChanged(() => heard.push('changed'))
  const stop = service.onLevel((level) => heard.push(level))
  events.listeners.get('dictation:changed')?.({ data: 0 })
  events.listeners.get('dictation:level')?.({ data: 0.4 })
  stop()
  expect(heard).toEqual(['changed', 0.4])
  expect(events.listeners.has('dictation:level')).toBe(false)
})
