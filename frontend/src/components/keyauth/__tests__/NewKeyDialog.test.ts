import { DOMWrapper, enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, expect, test } from 'vitest'
import { hostFormSubjectKey } from '../../../composables/hosts/useHostForm'
import { createTranslations } from '../../../locales/createTranslations'
import {
  FakeSshKeyService,
  keyFailure,
} from '../../../services/keyauth/__tests__/FakeSshKeyService'
import { sshKeyServiceKey } from '../../../services/keyauth/sshKeyService'
import { FakeTerminalClipboard } from '../../../services/terminal/__tests__/FakeTerminalClipboard'
import { terminalClipboardKey } from '../../../services/terminal/terminalClipboard'
import { useSecretEntryStore } from '../../../stores/credentials/useSecretEntryStore'
import { passwordAuthentication } from '../../../types/keyauth/authentication'
import NewKeyDialog from '../NewKeyDialog.vue'

enableAutoUnmount(afterEach)
beforeEach(() => setActivePinia(createPinia()))

const candidate = {
  id: 'h1',
  address: '203.0.113.7',
  port: 22,
  user: 'deploy',
  authentication: passwordAuthentication,
  password: '',
}

/** The dialog is not in the wrapper: it is teleported out of the form of the host. */
async function openDialog(service = new FakeSshKeyService()) {
  const clipboard = new FakeTerminalClipboard()
  const provide = {
    [sshKeyServiceKey as symbol]: service,
    [terminalClipboardKey as symbol]: clipboard,
    [hostFormSubjectKey as symbol]: { name: () => 'web-1', candidate: () => candidate },
  }
  const global = { plugins: [createTranslations()], provide }
  const wrapper = mount(NewKeyDialog, { props: { open: true }, global })
  await flushPromises()
  const page = new DOMWrapper(document.body)
  const click = async (name: string) => {
    await page.get(`[name="${name}"]`).trigger('click')
    await flushPromises()
  }
  const generate = async () => {
    await page.get('form').trigger('submit')
    await flushPromises()
  }
  return { wrapper, service, clipboard, page, click, generate }
}

test('makes a key, copies its public half and puts it in the form', async () => {
  const { wrapper, service, clipboard, page, click, generate } = await openDialog()
  await page.get('[name="new-passphrase"]').setValue('typed')
  await page.get('[name="repeat-passphrase"]').setValue('typed')
  await generate()
  expect(service.wishes).toEqual([
    {
      name: 'id_ed25519_web-1',
      kind: 'ed25519',
      comment: 'ana@laptop',
      passphrase: 'typed',
      keepPassphrase: true,
    },
  ])
  expect(page.text()).toContain('ED25519, with a passphrase')
  await click('copy-public-key')
  expect(clipboard.text).toBe('ssh-ed25519 AAAA ana@laptop')
  await click('use-new-key')
  expect(wrapper.emitted('use')).toEqual([['~/.ssh/id_ed25519_web-1']])
  expect(wrapper.emitted('update:open')).toEqual([[false]])
})

test('Escape is a decision, and another way out takes the keyboard', async () => {
  for (const [escapes, interrupted] of [
    [true, null],
    [false, { id: 'new-passphrase', name: '' }],
  ] as const) {
    const { wrapper, page } = await openDialog()
    await page.get('[name="new-passphrase"]').setValue('ty')
    if (escapes) page.get('dialog').element.dispatchEvent(new Event('cancel'))
    await wrapper.setProps({ open: false })
    await flushPromises()
    expect(useSecretEntryStore().interrupted).toEqual(interrupted)
    wrapper.unmount()
  }
})

test('makes no key while the passphrases differ', async () => {
  const { service, page, generate } = await openDialog()
  expect(page.text()).toContain('Without a passphrase')
  await page.get('[name="new-passphrase"]').setValue('typed')
  await generate()
  expect(page.get('[role="alert"]').text()).toBe('The two passphrases are not the same.')
  expect(service.wishes).toEqual([])
  await page.get('[name="repeat-passphrase"]').setValue('typed')
  await page.get('[name="keep-passphrase"]').setValue(false)
  await generate()
  expect(service.wishes[0]?.keepPassphrase).toBe(false)
})

test('says that the file is taken beside its name', async () => {
  const service = new FakeSshKeyService()
  service.error = keyFailure('file_taken')
  const { page, generate } = await openDialog(service)
  await generate()
  expect(page.get('[role="alert"]').text()).toContain('Pegasus never writes over a key')
  await page.get('[name="new-key-name"]').setValue('other')
  expect(page.find('[role="alert"]').exists()).toBe(false)
})

test('puts the key on the server, asking for the password it lacks', async () => {
  const service = new FakeSshKeyService()
  service.refusals = [keyFailure('install_password')]
  const { page, click, generate } = await openDialog(service)
  await generate()
  expect(page.text()).toContain('Adds one line to ~/.ssh/authorized_keys of deploy.')
  await click('put-key-on-host')
  expect(page.text()).toContain('Password of deploy on web-1')
  await page.get('[name="install-password"]').setValue('typed')
  await page.get('[data-install] form').trigger('submit')
  await flushPromises()
  expect(service.installs.map((install) => install.candidate.password)).toEqual(['', 'typed'])
  expect(page.text()).toContain('web-1 accepts this key now')
})

test('is not left by using the key while that goes to the server', async () => {
  const service = new FakeSshKeyService()
  let finish = () => {}
  service.answer = new Promise((resolve) => {
    finish = resolve
  })
  const { page, click, generate } = await openDialog(service)
  await generate()
  await click('put-key-on-host')
  expect(page.get('[name="use-new-key"]').attributes('disabled')).toBeDefined()
  finish()
  await flushPromises()
  expect(page.get('[name="use-new-key"]').attributes('disabled')).toBeUndefined()
})

test('offers another try after the server did not take the key', async () => {
  const service = new FakeSshKeyService()
  service.refusals = [keyFailure('install_failed')]
  const { page, click, generate } = await openDialog(service)
  await generate()
  await click('put-key-on-host')
  expect(page.text()).toContain('The key was not put on web-1.')
  await click('put-key-on-host')
  expect(page.get('[data-install]').attributes('data-install')).toBe('done')
})
