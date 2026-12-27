import { flushPromises } from '@vue/test-utils'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { type Component, defineComponent, h, ref, useTemplateRef } from 'vue'
import { useFormSecret } from '../../../composables/secretentry/useFormSecret'
import { codedError } from '../../../services/credentials/__tests__/FakeCredentialService'
import { type MountedHosts, mountHosts } from '../../hosts/__tests__/mountHosts'
import HostWorkspaceLayer from '../../hosts/HostWorkspaceLayer.vue'
import TabBar from '../../tabs/TabBar.vue'
import TerminalWorkspace from '../../terminal/TerminalWorkspace.vue'
import SecretPrompt from '../SecretPrompt.vue'
import {
  mountOpenTab,
  pointAt,
  pressDown,
  typeKeys,
  useControlledTime,
  wait,
} from './windowKeyboard'

const secret = '[name=credential]'
const acknowledge = '[name=acknowledge-interruption]'

beforeEach(useControlledTime)
afterEach(() => vi.useRealTimers())

/** A dialog another feature shows while `asking`, and what it was answered. */
function featurePrompt() {
  const asking = ref(false)
  const sent: string[] = []
  const answer = async (typed: string) => {
    sent.push(typed)
    asking.value = false
    return true
  }
  const texts = { label: 'sudo', submitText: 'Send', cancelText: 'Cancel', answering: false }
  const entry = { id: 'sudo-1', name: 'web-1' }
  const Prompt = defineComponent(
    () => () =>
      asking.value ? h(SecretPrompt, { entry, ...texts, answer, dismiss: async () => true }) : null,
  )
  const show = async (shown: boolean) => {
    asking.value = shown
    await flushPromises()
  }
  return { Prompt, sent, show }
}

/** The window with `overlay` over the terminal of each tab. */
function mountWithOverlay(overlay: Component) {
  const layers = defineComponent(() => () => [
    h(HostWorkspaceLayer),
    h(TabBar),
    h(TerminalWorkspace, { overlays: [overlay] }),
  ])
  return mountOpenTab(layers, false)
}

function isInert({ wrapper }: MountedHosts, selector: string): boolean {
  return wrapper.get(selector).element.closest('[inert]') !== null
}

test('a dialog that leaves over the host editor locks the editor too', async () => {
  const { Prompt, show } = featurePrompt()
  const mounted = await mountOpenTab(
    defineComponent(() => () => [h(HostWorkspaceLayer), h(Prompt)]),
  )
  await pointAt(mounted, '[name=add-host]')
  await show(true)
  await show(false)
  await typeKeys('s3cret')
  const name = mounted.wrapper.get<HTMLInputElement>('[name=host-name]').element
  expect(name.value).toBe('')
  expect(isInert(mounted, acknowledge)).toBe(false)
  await wait()
  await pointAt(mounted, acknowledge)
  await pointAt(mounted, '[name=host-name]')
  await typeKeys('cache')
  expect(name.value).toBe('cache')
})

test('a dialog in the layer of a tab is reachable and gets the only keys', async () => {
  const { Prompt, sent, show } = featurePrompt()
  const mounted = await mountWithOverlay(Prompt)
  await show(true)
  expect(isInert(mounted, secret)).toBe(false)
  await typeKeys('blind')
  await pointAt(mounted, secret)
  await typeKeys('s3cret\n')
  expect(sent).toEqual(['s3cret'])
  expect(mounted.terminal.typed).toEqual([])
})

test('a dialog that leaves the layer of a tab by itself locks the terminal', async () => {
  const { Prompt, show } = featurePrompt()
  const mounted = await mountWithOverlay(Prompt)
  await show(true)
  await pointAt(mounted, secret)
  await typeKeys('s3c')
  await show(false)
  mounted.terminalInput.focus()
  await typeKeys('ret\n')
  expect(mounted.terminal.typed).toEqual([])
  expect(mounted.wrapper.get('.interrupted').text()).toContain('web-1')
  await wait()
  await pointAt(mounted, acknowledge)
  await typeKeys('ls')
  expect(mounted.terminal.typed.join('')).toBe('ls')
})

test('a dialog in a tab that is not on screen leaves the keys to the others', async () => {
  const { Prompt, show } = featurePrompt()
  const mounted = await mountWithOverlay(Prompt)
  await show(true)
  await pointAt(mounted, '[name=new-tab]')
  await pointAt(mounted, '[name=address]')
  await typeKeys('10.0.0.9')
  await show(false)
  await typeKeys('9')
  const address = mounted.wrapper.get<HTMLInputElement>('[name=address]').element
  expect(address.value).toBe('10.0.0.99')
  expect(mounted.wrapper.find('.interrupted').exists()).toBe(false)
})

test('a form with a secret in the layer of a tab locks the terminal when it goes', async () => {
  const shown = ref(true)
  const SecretForm = defineComponent(() => {
    const section = useTemplateRef<HTMLElement>('section')
    useFormSecret(section, () => ({ id: 'reconnect', name: 'web-1' }))
    return () => h('form', [h('div', { ref: 'section' }, [h('input', { name: 'again' })])])
  })
  const mounted = await mountWithOverlay(
    defineComponent(() => () => (shown.value ? h(SecretForm) : null)),
  )
  expect(isInert(mounted, '[name=again]')).toBe(false)
  await pointAt(mounted, '[name=again]')
  await typeKeys('s3c')
  shown.value = false
  await flushPromises()
  await typeKeys('ret\n')
  expect(mounted.terminal.typed).toEqual([])
})

test('a field loses the focus with the first key of an input method', async () => {
  const mounted = await mountOpenTab()
  const filter = mounted.wrapper.get<HTMLInputElement>('[name=name-filter]').element
  filter.focus()
  mounted.credentials.ask({ opener: 'agent' })
  await flushPromises()
  await pressDown('Process')
  expect(document.activeElement).toBe(document.body)
})

test('Tab goes around inside the dialog, and never into it', async () => {
  const mounted = await mountOpenTab()
  mounted.credentials.ask({ opener: 'agent' })
  await flushPromises()
  const field = mounted.wrapper.get(secret).element
  await pressDown('Tab')
  expect(document.activeElement).not.toBe(field)
  await pointAt(mounted, secret)
  await pressDown('Tab', true)
  expect(document.activeElement).toBe(mounted.wrapper.get('[name=dismiss-credential]').element)
  await pressDown('Tab')
  expect(document.activeElement).toBe(field)
})

test('a held Enter in the quick connection form sends the password once', async () => {
  const mounted = await mountHosts(undefined, undefined, true)
  mounted.terminal.openError = codedError('terminal.unreachable')
  await mounted.wrapper.get('[name=address]').setValue('203.0.113.7')
  await mounted.wrapper.get('[name=user]').setValue('deploy')
  await pointAt(mounted, '.connect [name=password]')
  await typeKeys('pw')
  for (let repeat = 0; repeat < 4; repeat++) await pressDown('Enter')
  expect(mounted.terminal.logins.map((login) => login.password)).toEqual(['pw'])
})
