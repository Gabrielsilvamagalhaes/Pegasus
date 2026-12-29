import { mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { usageSpan } from '../../../composables/monitoring/usage'
import { createTranslations } from '../../../locales/createTranslations'
import UsageChart from '../UsageChart.vue'

function show(shares: readonly number[]) {
  const points = shares.map((share, index) => ({ at: (index * usageSpan) / 2, share }))
  return mount(UsageChart, {
    props: { title: 'CPU', points },
    global: { plugins: [createTranslations()] },
  })
}

test('the newest point is at the right, and time runs to it', () => {
  const chart = show([0, 1])
  expect(chart.get('.line').attributes('d')).toBe('M150.0 71.0L300.0 1.0')
  expect(chart.get('svg').attributes('aria-label')).toBe('CPU over the last 5 minutes')
})

test('one point is no line yet', () => {
  expect(show([0.5]).get('.line').attributes('d')).toBe('')
})

test('the pointer tells the value under it, until it leaves', async () => {
  const chart = show([0.1, 0.42, 0.9])
  const plot = chart.get('.chart')
  plot.element.getBoundingClientRect = () => new DOMRect(0, 0, 200, 72)
  await plot.trigger('mousemove', { clientX: 104 })
  expect(chart.get('.tip').text()).toContain('42% at')
  await plot.trigger('mouseleave')
  expect(chart.find('.tip').exists()).toBe(false)
})
