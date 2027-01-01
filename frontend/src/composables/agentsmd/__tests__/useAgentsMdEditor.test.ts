import { flushPromises } from '@vue/test-utils'
import { afterEach, expect, test } from 'vitest'
import { type EffectScope, effectScope } from 'vue'
import {
  agentsMdError,
  FakeAgentsMdService,
} from '../../../services/agentsmd/__tests__/FakeAgentsMdService'
import { FakeEditorKit } from '../../../services/files/__tests__/FakeEditorKit'
import { type AgentsMdEditor, useAgentsMdEditor } from '../useAgentsMdEditor'

const scopes: EffectScope[] = []
afterEach(() => {
  for (const scope of scopes.splice(0)) scope.stop()
})

async function open(service: FakeAgentsMdService) {
  const kit = new FakeEditorKit()
  const scope = effectScope()
  scopes.push(scope)
  const editor = scope.run(() => useAgentsMdEditor(service, () => kit.load({}), 'a'))
  await flushPromises()
  const type = (text: string) => kit.buffers[0]?.write(text)
  return { editor: editor as AgentsMdEditor, type }
}

async function returnToWindow(): Promise<void> {
  window.dispatchEvent(new Event('focus'))
  await flushPromises()
}

test('saves what was typed', async () => {
  const service = new FakeAgentsMdService({ a: 'old' })
  const { editor, type } = await open(service)
  expect([editor.isChanged.value, editor.bytes.value]).toEqual([false, 3])
  type('né')
  expect([editor.isChanged.value, editor.bytes.value]).toEqual([true, 3])
  expect(await editor.save()).toBe(true)
  expect([service.texts.a, editor.isChanged.value]).toEqual(['né', false])
})

test('does not send a text that no agent would get', async () => {
  const service = new FakeAgentsMdService()
  const { editor, type } = await open(service)
  type('x'.repeat(16 * 1024 + 1))
  expect(editor.isTooLong.value).toBe(true)
  expect(await editor.save()).toBe(false)
  expect(service.texts.a).toBeUndefined()
})

test('keeps the text when the file was not saved', async () => {
  const service = new FakeAgentsMdService()
  const { editor, type } = await open(service)
  type('mine')
  service.saveError = agentsMdError('storage', 'disk full')
  expect(await editor.save()).toBe(false)
  expect(editor.failure.value?.code).toBe('agentsmd.storage')
  expect([editor.isChanged.value, editor.isConflict.value]).toEqual([true, false])
})

test('asks what to do with a file that another program changed', async () => {
  const service = new FakeAgentsMdService({ a: 'old' })
  const { editor, type } = await open(service)
  type('mine')
  service.texts.a = 'theirs'
  await returnToWindow()
  expect(editor.isConflict.value).toBe(true)
  expect(await editor.save()).toBe(false)
  expect(service.texts.a).toBe('theirs')
  await editor.keepMine()
  expect(editor.isConflict.value).toBe(false)
  expect(await editor.save()).toBe(true)
  expect(service.texts.a).toBe('mine')
})

test('can take the file that another program changed', async () => {
  const service = new FakeAgentsMdService({ a: 'old' })
  const { editor, type } = await open(service)
  type('mine')
  service.texts.a = 'theirs'
  expect(await editor.save()).toBe(false)
  await editor.loadTheirs()
  expect(editor.buffer.value?.toSave().text).toBe('theirs')
  expect([editor.isChanged.value, editor.isConflict.value]).toEqual([false, false])
})

test('follows the file while nothing was typed', async () => {
  const service = new FakeAgentsMdService({ a: 'old' })
  const { editor } = await open(service)
  service.texts.a = 'theirs'
  await returnToWindow()
  expect(editor.buffer.value?.toSave().text).toBe('theirs')
  expect(editor.failure.value).toBeNull()
})

test('reads again a file that could not be read', async () => {
  const service = new FakeAgentsMdService({ a: 'rules' })
  service.error = agentsMdError('not_text')
  const { editor } = await open(service)
  expect([editor.buffer.value, editor.failure.value?.code]).toEqual([null, 'agentsmd.not_text'])
  service.error = null
  await editor.read()
  expect(editor.buffer.value?.toSave().text).toBe('rules')
  expect(editor.failure.value).toBeNull()
})
