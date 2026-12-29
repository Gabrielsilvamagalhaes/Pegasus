import { expect, test } from 'vitest'
import { ref } from 'vue'
import { useRowWindow } from '../useRowWindow'
import { withSetup } from './withSetup'

function scrollList(count: number) {
  const element = document.createElement('div')
  Object.defineProperty(element, 'clientHeight', { value: 260 })
  const { result } = withSetup(() => useRowWindow(ref(element), () => count, 26))
  const scrollTo = (top: number) => {
    element.scrollTop = top
    result.onScroll()
  }
  return { ...result, element, scrollTo, drawn: () => [result.first.value, result.end.value] }
}

test('draws what is in sight and a little more, however many there are', () => {
  const { drawn, scrollTo } = scrollList(20_000)
  expect(drawn()).toEqual([0, 28])
  scrollTo(26 * 1000)
  expect(drawn()).toEqual([988, 1028])
  scrollTo(26 * 19_990)
  expect(drawn()).toEqual([19_978, 20_000])
})

test('draws a short list whole', () => {
  expect(scrollList(3).drawn()).toEqual([0, 3])
})

test('scrolls no more than it takes to see a row', () => {
  const { element, scrollToRow } = scrollList(100)
  scrollToRow(9)
  expect(element.scrollTop).toBe(0)
  scrollToRow(20)
  expect(element.scrollTop).toBe(26 * 11)
  scrollToRow(5)
  expect(element.scrollTop).toBe(26 * 5)
})
