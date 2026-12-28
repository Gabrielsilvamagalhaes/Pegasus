import { mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import ClaudeMark from '../ClaudeMark.vue'
import PegasusMark from '../PegasusMark.vue'
import WindowIcon from '../WindowIcon.vue'

test.each([
  ['an icon', () => mount(WindowIcon, { props: { name: 'close', label: 'Lost' } })],
  ['the mark', () => mount(PegasusMark, { props: { size: 18, label: 'Lost' } })],
])('%s with a label is an image with that name', (_, mountIcon) => {
  const svg = mountIcon().get('svg')
  expect([svg.attributes('role'), svg.attributes('aria-label')]).toEqual(['img', 'Lost'])
})

test.each([
  ['an icon', () => mount(WindowIcon, { props: { name: 'close' } })],
  ['the mark', () => mount(PegasusMark, { props: { size: 18 } })],
  ['the symbol of Claude', () => mount(ClaudeMark, { props: { size: 18 } })],
])('%s without a label is hidden from a screen reader', (_, mountIcon) => {
  expect(mountIcon().get('svg').attributes('aria-hidden')).toBe('true')
})

test('the simple mark leaves the prompt out', () => {
  expect(
    mount(PegasusMark, { props: { size: 64 } })
      .find('.prompt')
      .exists(),
  ).toBe(true)
  const simple = mount(PegasusMark, { props: { size: 18, simple: true } })
  expect(simple.find('.prompt').exists()).toBe(false)
})
