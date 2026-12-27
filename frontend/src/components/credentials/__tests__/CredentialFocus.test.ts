import { flushPromises } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { type MountedHosts, mountHosts } from '../../hosts/__tests__/mountHosts'
import HostWorkspaceLayer from '../../hosts/HostWorkspaceLayer.vue'

const prompt = '[role=dialog]'
const secret = '[name=credential]'
const interruption = '.interrupted'
const acknowledge = '[name=acknowledge-interruption]'

/** A window with one session on screen, whose terminal has the keyboard. */
async function mountWithTerminal() {
  const mounted = await mountHosts(undefined, HostWorkspaceLayer, true)
  await mounted.click('[data-host=b] [name=connect]')
  mounted.credentials.succeed('b')
  await flushPromises()
  const [screen] = mounted.screens
  if (!screen?.focused) throw new Error('the terminal should have the keyboard')
  // What it does from now on tells whether it took the focus again.
  const leaveTerminal = () => {
    screen.focused = false
  }
  leaveTerminal()
  return { ...mounted, screen, leaveTerminal }
}

/** Clicks into the field and types, as a person does. */
async function typeInto({ wrapper }: MountedHosts, text: string): Promise<void> {
  const field = wrapper.get<HTMLInputElement>(secret)
  field.element.focus()
  await field.setValue(text)
}

/** Sends keys to whatever has the keyboard: a field, the terminal or nothing. */
async function keepTyping({ screens, submit }: MountedHosts, text: string): Promise<void> {
  const active = document.activeElement
  for (const screen of screens) if (screen.focused) screen.type(`${text}\r`)
  if (active instanceof HTMLInputElement) {
    active.value += text
    active.dispatchEvent(new Event('input', { bubbles: true }))
    if (active.closest(prompt)) await submit(prompt)
  }
  await flushPromises()
}

test('the rest of a password does not reach the shell when its question ends', async () => {
  const mounted = await mountWithTerminal()
  const { credentials, terminal, wrapper, screen, click } = mounted
  credentials.ask({ opener: 'agent' })
  await flushPromises()
  await typeInto(mounted, 's3c')
  credentials.settle('q1')
  await flushPromises()
  await keepTyping(mounted, 'ret')
  expect(screen.focused).toBe(false)
  expect(terminal.typed).toEqual([])
  expect(wrapper.get(interruption).text()).toContain('db-1')
  expect(wrapper.get('.workspace').attributes('inert')).toBeDefined()
  await click(acknowledge)
  expect(wrapper.find(interruption).exists()).toBe(false)
  expect(screen.focused).toBe(true)
})

test('the rest of a password does not reach the question of another host', async () => {
  const mounted = await mountWithTerminal()
  const { credentials, terminal, wrapper, click } = mounted
  const terminalInput = document.body.appendChild(document.createElement('textarea'))
  terminalInput.focus()
  credentials.ask({ opener: 'agent' })
  await flushPromises()
  terminalInput.remove()
  credentials.ask({ questionId: 'q2', hostId: 'c', label: 'mail-1', opener: 'agent' })
  await flushPromises()
  await typeInto(mounted, 's3c')
  credentials.settle('q1')
  await flushPromises()
  await keepTyping(mounted, 'ret')
  expect(credentials.answers).toEqual([])
  expect(terminal.typed).toEqual([])
  expect(wrapper.find(prompt).exists()).toBe(false)
  expect(wrapper.get(interruption).text()).toContain('mail-1 is waiting for its own credential.')
  await click(acknowledge)
  expect(wrapper.get(prompt).text()).toContain('This is another host. db-1 is no longer asking.')
  expect(wrapper.get<HTMLInputElement>(secret).element.value).toBe('')
  expect(document.activeElement).toBe(wrapper.get(secret).element)
})

test('Enter does not acknowledge the interruption, which nothing focuses', async () => {
  const mounted = await mountWithTerminal()
  mounted.credentials.ask({ opener: 'agent' })
  await flushPromises()
  await typeInto(mounted, 's3c')
  mounted.credentials.settle('q1')
  await flushPromises()
  const button = mounted.wrapper.get(acknowledge).element
  expect(document.activeElement).not.toBe(button)
  const enter = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true })
  button.dispatchEvent(enter)
  expect(enter.defaultPrevented).toBe(true)
})

test('the question after an answered one waits for a click', async () => {
  const mounted = await mountWithTerminal()
  const { credentials, wrapper, submit } = mounted
  credentials.ask({ opener: 'agent' })
  credentials.ask({ questionId: 'q2', hostId: 'c', label: 'mail-1', opener: 'agent' })
  await flushPromises()
  await typeInto(mounted, 's3cret')
  await submit(prompt)
  await keepTyping(mounted, '')
  expect(credentials.answers.map(({ id }) => id)).toEqual(['q1'])
  expect(wrapper.find(interruption).exists()).toBe(false)
  expect(wrapper.get('.other-host').text()).toContain('This is another host.')
  expect(document.activeElement).not.toBe(wrapper.get(secret).element)
})

test('a question that arrives right after a key takes no focus', async () => {
  const { credentials, wrapper } = await mountWithTerminal()
  window.dispatchEvent(new KeyboardEvent('keydown', { key: 'x' }))
  credentials.ask({ opener: 'agent' })
  await flushPromises()
  expect(document.activeElement).not.toBe(wrapper.get(secret).element)
})

test('a question that ends untouched gives the terminal back, unless a field is in use', async () => {
  const { credentials, wrapper, screen, leaveTerminal } = await mountWithTerminal()
  const filter = wrapper.get<HTMLInputElement>('[name=name-filter]').element
  filter.focus()
  credentials.ask({ opener: 'agent' })
  await flushPromises()
  credentials.settle('q1')
  await flushPromises()
  expect(screen.focused).toBe(false)
  credentials.ask({ questionId: 'q2', opener: 'agent' })
  await flushPromises()
  leaveTerminal()
  filter.blur()
  credentials.settle('q2')
  await flushPromises()
  expect(wrapper.find(interruption).exists()).toBe(false)
  expect(screen.focused).toBe(true)
})

test('a password retyped while the host form saves does not reach the shell', async () => {
  const mounted = await mountWithTerminal()
  const { credentials, wrapper, screen, terminal, click, submit } = mounted
  let finishSaving = () => {}
  credentials.savePassword = () =>
    new Promise((resolve) => {
      finishSaving = resolve
    })
  await click('[data-host=a] [name=edit]')
  const field = wrapper.get<HTMLInputElement>('[name=saved-password]')
  field.element.focus()
  await field.setValue('s3cret')
  await submit('.editor form')
  await field.setValue('s3c')
  finishSaving()
  await flushPromises()
  expect(wrapper.find('.editor').exists()).toBe(false)
  await keepTyping(mounted, 'ret')
  expect(screen.focused).toBe(false)
  expect(terminal.typed).toEqual([])
  expect(wrapper.find(interruption).exists()).toBe(true)
})
