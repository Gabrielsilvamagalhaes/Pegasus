import { mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { ref } from 'vue'
import { isGlassShownKey } from '../../../services/glass/isGlassShown'
import controls from '../../../styles/controls.css?raw'
import DialogBody from '../DialogBody.vue'

const sources = import.meta.glob<string>('../../../**/*.vue', {
  query: '?raw',
  import: 'default',
  eager: true,
})

test('its content is beside the glass, not on what scrolls with it', () => {
  const wrapper = mount(DialogBody, {
    slots: { default: '<p>question</p>' },
    global: { provide: { [isGlassShownKey as symbol]: ref(true) } },
  })
  expect(wrapper.get('.dialog-body').text()).toBe('question')
  expect(wrapper.find('.dialog-body .glass-plate').exists()).toBe(false)
  expect(wrapper.find('.glass-plate').exists()).toBe(true)
})

// In WebKitGTK a dialog of glass that began to scroll while it opened showed no text and no
// button, and any that scrolls hides the buttons of AboveModal.vue. No unit test can see
// that, so this holds on to what prevents it.
test('no dialog scrolls itself', () => {
  expect(controls).toMatch(/:where\(dialog\) \{[^}]*overflow: clip;/)
  const dialogs = Object.entries(sources).filter(([, source]) => /<dialog\b/.test(source))
  expect(dialogs.length).toBeGreaterThan(4)
  const scrolling = dialogs.filter(
    ([, source]) => !source.includes('<DialogBody>') && !source.includes('overflow: visible;'),
  )
  expect(scrolling.map(([path]) => path)).toEqual([])
})
