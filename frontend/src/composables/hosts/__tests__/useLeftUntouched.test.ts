import { createPinia, setActivePinia } from 'pinia'
import { expect, test } from 'vitest'
import { effectScope, nextTick } from 'vue'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import { useLeftUntouched } from '../useLeftUntouched'

test.each([
  [false, 1],
  [true, 0],
])('with something typed: %s, picking a tab closes it %i times', async (isTouched, times) => {
  setActivePinia(createPinia())
  let closed = 0
  const scope = effectScope()
  scope.run(() =>
    useLeftUntouched(
      () => isTouched,
      () => {
        closed += 1
      },
    ),
  )
  useTabStore().showNewConnection()
  await nextTick()
  expect(closed).toBe(times)
  scope.stop()
})
