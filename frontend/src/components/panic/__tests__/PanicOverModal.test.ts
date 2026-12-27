import { mount } from '@vue/test-utils'
import { afterEach, expect, test, vi } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { FakePanicService } from '../../../services/panic/__tests__/FakePanicService'
import { panicServiceKey } from '../../../services/panic/panicService'
import HostKeyDialog from '../../hostkey/HostKeyDialog.vue'
import PanicControl from '../PanicControl.vue'

afterEach(() => {
  document.body.innerHTML = ''
})

function mountControl(service: FakePanicService) {
  return mount(PanicControl, {
    attachTo: document.body,
    global: { plugins: [createTranslations()], provide: { [panicServiceKey as symbol]: service } },
  })
}

function openDialog(): HTMLDialogElement {
  const dialog = document.body.appendChild(document.createElement('dialog'))
  dialog.showModal()
  return dialog
}

const stopIn = (scope: ParentNode) => scope.querySelector<HTMLElement>('[name=panic-stop]')

/** Outside a modal dialog the window is inert, so the button has to be inside it. */
async function expectStopIn(dialog: HTMLDialogElement): Promise<void> {
  await vi.waitFor(() => expect(stopIn(dialog)).not.toBeNull())
}

test('moves into a modal dialog, where one click still blocks', async () => {
  const service = new FakePanicService()
  mountControl(service)
  const dialog = openDialog()
  await expectStopIn(dialog)
  stopIn(dialog)?.click()
  expect(service.calls).toContain('block')
})

test('follows the dialog on top and comes back when it closes or leaves', async () => {
  const wrapper = mountControl(new FakePanicService())
  const below = openDialog()
  await expectStopIn(below)
  const above = openDialog()
  await expectStopIn(above)
  above.remove()
  await expectStopIn(below)
  below.close()
  await vi.waitFor(() => expect(below.querySelector('[name=panic-stop]')).toBeNull())
  expect(stopIn(document.body)).not.toBeNull()
  wrapper.unmount()
})

test('does not take the focus when a dialog opens', async () => {
  mountControl(new FakePanicService())
  const dialog = document.body.appendChild(document.createElement('dialog'))
  const field = dialog.appendChild(document.createElement('input'))
  dialog.showModal()
  field.focus()
  await expectStopIn(dialog)
  expect(document.activeElement).toBe(field)
})

test('is inside the host key question and back in place once that is gone', async () => {
  const wrapper = mountControl(new FakePanicService())
  const question = mount(HostKeyDialog, {
    attachTo: document.body,
    props: {
      question: { id: 'q', address: '203.0.113.7', port: 22, algorithm: 'a', fingerprint: 'f' },
      answering: false,
      failure: null,
    },
    global: { plugins: [createTranslations()] },
  })
  const dialog = question.get('dialog').element
  await expectStopIn(dialog)
  question.unmount()
  await vi.waitFor(() => expect(stopIn(wrapper.element.parentElement ?? document)).not.toBeNull())
  expect(dialog.querySelector('[name=panic-stop]')).toBeNull()
})
