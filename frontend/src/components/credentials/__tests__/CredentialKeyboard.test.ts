import { flushPromises } from '@vue/test-utils'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { codedError } from '../../../services/credentials/__tests__/FakeCredentialService'
import type { MountedHosts } from '../../hosts/__tests__/mountHosts'
import {
  mountOpenTab,
  pointAt,
  pressDown,
  typeKeys,
  useControlledTime,
  wait,
} from '../../secretentry/__tests__/windowKeyboard'

const prompt = '[role=dialog]'
const secret = '[name=credential]'
const interruption = '.interrupted'
const acknowledge = '[name=acknowledge-interruption]'
const webQuestion = { questionId: 'q2', hostId: 'b', label: 'web-1' }

beforeEach(useControlledTime)
afterEach(() => vi.useRealTimers())

async function askAsAgent({ credentials }: MountedHosts, changes = {}): Promise<void> {
  credentials.ask({ opener: 'agent', ...changes })
  await flushPromises()
}

async function endByItself({ credentials }: MountedHosts, id = 'q1'): Promise<void> {
  credentials.settle(id)
  await flushPromises()
}

function secretField({ wrapper }: MountedHosts): HTMLInputElement {
  return wrapper.get<HTMLInputElement>(secret).element
}

// Regressions for issue #5: keys typed for a secret went to the remote shell.

test('a password typed without a click in the field reaches no shell', async () => {
  const mounted = await mountOpenTab()
  const { terminal, credentials, wrapper, terminalInput } = mounted
  await askAsAgent(mounted)
  await typeKeys('s3c')
  await endByItself(mounted)
  await typeKeys('ret\n')
  await wait()
  await typeKeys('again\n')
  expect(terminal.typed).toEqual([])
  expect(credentials.answers).toEqual([])
  expect(wrapper.get(interruption).text()).toContain('db-1')
  await pointAt(mounted, acknowledge)
  expect(wrapper.find(interruption).exists()).toBe(false)
  expect(document.activeElement).toBe(terminalInput)
  await typeKeys('ls')
  expect(terminal.typed.join('')).toBe('ls')
})

test('nothing typed for the dialog changes that: keys wait for a gesture', async () => {
  const mounted = await mountOpenTab()
  await askAsAgent(mounted)
  await wait()
  await endByItself(mounted)
  await wait()
  await typeKeys('s3cret\n')
  expect(mounted.terminal.typed).toEqual([])
})

test('the rest of a password typed in the field reaches no shell', async () => {
  const mounted = await mountOpenTab()
  await askAsAgent(mounted)
  await pointAt(mounted, secret)
  await typeKeys('s3c')
  expect(secretField(mounted).value).toBe('s3c')
  await endByItself(mounted)
  await typeKeys('ret\n')
  expect(mounted.terminal.typed).toEqual([])
  expect(mounted.credentials.answers).toEqual([])
})

test('a click meant for the dialog that just left does not open the keyboard', async () => {
  const mounted = await mountOpenTab()
  await askAsAgent(mounted)
  await endByItself(mounted)
  await pointAt(mounted, acknowledge)
  await pointAt(mounted, '.interrupted p')
  await typeKeys('s3cret\n')
  expect(mounted.terminal.typed).toEqual([])
  expect(mounted.wrapper.find(interruption).exists()).toBe(true)
})

test('retyping a rejected password of the agent, with a tab open, reaches no shell', async () => {
  const mounted = await mountOpenTab()
  const { terminal, credentials, terminalInput } = mounted
  await askAsAgent(mounted)
  await pointAt(mounted, secret)
  await typeKeys('typo\n')
  expect(document.activeElement).toBe(terminalInput)
  await wait(2000)
  await askAsAgent(mounted, { questionId: 'q2', attempt: 2, reason: 'rejected' })
  expect(document.activeElement).not.toBe(secretField(mounted))
  await typeKeys('s3c')
  await endByItself(mounted, 'q2')
  await typeKeys('ret\n')
  expect(terminal.typed).toEqual([])
  expect(credentials.answers.map((answer) => answer.secret)).toEqual(['typo'])
})

test('a held Enter answers once and presses nothing in the shell', async () => {
  const mounted = await mountOpenTab()
  const { credentials, terminal } = mounted
  await askAsAgent(mounted)
  await pointAt(mounted, secret)
  await typeKeys('typo')
  for (let attempt = 2; attempt <= 6; attempt++) {
    for (let repeat = 0; repeat < 4; repeat++) await pressDown('Enter')
    await askAsAgent(mounted, { questionId: `q${attempt}`, attempt, reason: 'rejected' })
    await pressDown('Enter')
    await pointAt(mounted, secret)
  }
  expect(credentials.answers.map((answer) => answer.secret)).toEqual(['typo'])
  expect(terminal.typed).toEqual([])
})

test('a queued question of another host does not appear with the focus', async () => {
  const mounted = await mountOpenTab()
  const { credentials, wrapper, terminal } = mounted
  await askAsAgent(mounted, webQuestion)
  await askAsAgent(mounted)
  await pointAt(mounted, '[data-host=b] [name=connect]')
  await pointAt(mounted, '[data-host=a] [name=connect]')
  expect(wrapper.find(interruption).exists()).toBe(false)
  expect(wrapper.get(prompt).text()).toContain('Log in to db-1')
  expect(document.activeElement).toBe(secretField(mounted))
  await typeKeys('s3cret\nextra\n')
  expect(credentials.answers.map(({ id, secret: sent }) => [id, sent])).toEqual([['q1', 's3cret']])
  expect(wrapper.get(prompt).text()).toContain('This is another host. db-1 is no longer asking.')
  expect(secretField(mounted).value).toBe('')
  expect(terminal.typed).toEqual([])
})

test('the rest of a password does not reach the next question', async () => {
  const mounted = await mountOpenTab()
  const { credentials, wrapper } = mounted
  await askAsAgent(mounted)
  await askAsAgent(mounted, webQuestion)
  await pointAt(mounted, secret)
  await typeKeys('s3c')
  await endByItself(mounted)
  expect(wrapper.find(prompt).exists()).toBe(false)
  await typeKeys('ret\n')
  await wait()
  await pointAt(mounted, acknowledge)
  expect(wrapper.get(prompt).text()).toContain('Log in to web-1')
  expect(secretField(mounted).value).toBe('')
  expect(document.activeElement).toBe(secretField(mounted))
  expect(credentials.answers).toEqual([])
})

test('an answer that came too late does not open the keyboard', async () => {
  const mounted = await mountOpenTab()
  const { credentials, terminal, wrapper } = mounted
  await askAsAgent(mounted)
  await pointAt(mounted, secret)
  credentials.answer = async () => {
    credentials.settle('q1')
    await wait(0)
    throw codedError('credentials.question_expired')
  }
  await typeKeys('s3cret\nmore\n')
  expect(terminal.typed).toEqual([])
  expect(wrapper.find(interruption).exists()).toBe(true)
})

test('no other field gets keys until the user picks one', async () => {
  const mounted = await mountOpenTab()
  const filter = mounted.wrapper.get<HTMLInputElement>('[name=name-filter]').element
  filter.focus()
  await askAsAgent(mounted)
  await typeKeys('s3c')
  await pointAt(mounted, '[name=name-filter]')
  await typeKeys('r')
  await endByItself(mounted)
  filter.focus()
  await typeKeys('et\n')
  expect(filter.value).toBe('')
  await pointAt(mounted, '[name=name-filter]')
  await typeKeys('web')
  expect(filter.value).toBe('web')
  expect(mounted.wrapper.find(interruption).exists()).toBe(false)
  expect(mounted.terminal.typed).toEqual([])
})

test('leaving a question for a tab, or cancelling it, gives the terminal its keys', async () => {
  const mounted = await mountOpenTab()
  const { credentials, wrapper, terminal } = mounted
  await pointAt(mounted, '[data-host=a] [name=connect]')
  credentials.ask()
  await flushPromises()
  expect(document.activeElement).toBe(secretField(mounted))
  await pointAt(mounted, '[data-tab] [name=activate-tab]')
  expect(credentials.dismissed).toEqual(['q1'])
  await askAsAgent(mounted, { questionId: 'q3' })
  await pointAt(mounted, '[name=dismiss-credential]')
  expect(wrapper.find(interruption).exists()).toBe(false)
  await typeKeys('ls')
  expect(terminal.typed.join('')).toBe('ls')
})

test('a question under the host editor leaves the keys to the editor', async () => {
  const mounted = await mountOpenTab()
  await pointAt(mounted, '[name=add-host]')
  await askAsAgent(mounted)
  await typeKeys('ca')
  await endByItself(mounted)
  await typeKeys('che')
  const { wrapper } = mounted
  expect(wrapper.get<HTMLInputElement>('[name=host-name]').element.value).toBe('cache')
  await pointAt(mounted, '.editor [name=close]')
  expect(wrapper.find(interruption).exists()).toBe(false)
})

test.each([
  ['retyped while the host form saves', 's3c', 'ret\n', true],
  ['saved with the host form', '', '', false],
])('a password %s reaches no shell', async (_, retyped, rest, interrupted) => {
  const mounted = await mountOpenTab()
  const { credentials, wrapper, terminal } = mounted
  let finishSaving = () => {}
  credentials.savePassword = () => new Promise((resolve) => (finishSaving = resolve))
  await pointAt(mounted, '[data-host=a] [name=edit]')
  await pointAt(mounted, '[name=saved-password]')
  await typeKeys(`s3cret\n${retyped}`)
  finishSaving()
  await flushPromises()
  expect(wrapper.find('.editor').exists()).toBe(false)
  await typeKeys(rest)
  expect(terminal.typed).toEqual([])
  expect(wrapper.find(interruption).exists()).toBe(interrupted)
})
