import { mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { defineComponent } from 'vue'
import { createTranslations } from '../../../locales/createTranslations'
import { useLastConnectionText } from '../useLastConnectionText'

const now = new Date(2027, 0, 1, 15, 0).getTime()
const daysAgo = (days: number) => new Date(2027, 0, 1 - days, 12, 0).getTime()

function textsOf(...times: number[]): string[] {
  let texts: string[] = []
  const reader = defineComponent(() => {
    const textOf = useLastConnectionText()
    texts = times.map((at) => textOf(at, now))
    return () => null
  })
  mount(reader, { global: { plugins: [createTranslations()] } })
  return texts
}

test('says how long ago, in the unit that a person would use', () => {
  expect(textsOf(now, now - 60_000, now - 12 * 60_000, now - 3_600_000)).toEqual([
    'Last connected just now',
    'Last connected 1 minute ago',
    'Last connected 12 minutes ago',
    'Last connected 1 hour ago',
  ])
  expect(textsOf(daysAgo(1) - 9e6, daysAgo(5))).toEqual([
    'Last connected yesterday',
    'Last connected 5 days ago',
  ])
})

test('says the day when it is long ago, with the year when it could be another one', () => {
  const day = (at: number, year?: 'numeric') =>
    new Date(at).toLocaleDateString(undefined, { month: 'short', day: 'numeric', year })
  expect(textsOf(daysAgo(20), daysAgo(400))).toEqual([
    `Last connected on ${day(daysAgo(20))}`,
    `Last connected on ${day(daysAgo(400), 'numeric')}`,
  ])
})
