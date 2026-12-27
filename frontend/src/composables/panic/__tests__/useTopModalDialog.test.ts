import { mount } from '@vue/test-utils'
import { afterEach, expect, test, vi } from 'vitest'
import { defineComponent, h, type Ref } from 'vue'
import { useTopModalDialog } from '../useTopModalDialog'

afterEach(() => {
  document.body.innerHTML = ''
})

function watchDialogs(): Readonly<Ref<HTMLDialogElement | null>> {
  let top: Readonly<Ref<HTMLDialogElement | null>> | undefined
  mount(
    defineComponent(() => {
      top = useTopModalDialog()
      return () => h('p')
    }),
    { attachTo: document.body },
  )
  if (!top) throw new Error('useTopModalDialog did not run; expected setup to run on mount')
  return top
}

test('follows the order of opening, not the one in the document', async () => {
  const first = document.body.appendChild(document.createElement('dialog'))
  const second = document.body.appendChild(document.createElement('dialog'))
  const top = watchDialogs()
  expect(top.value).toBeNull()
  second.showModal()
  await vi.waitFor(() => expect(top.value).toBe(second))
  first.showModal()
  await vi.waitFor(() => expect(top.value).toBe(first))
  first.close()
  await vi.waitFor(() => expect(top.value).toBe(second))
})
