import { expect, test } from 'vitest'
import { createBrowserNetworkStatus } from '../networkStatus'

test('tells when the network goes and comes, until nobody listens', () => {
  const status = createBrowserNetworkStatus(window)
  const heard: boolean[] = []
  const stop = status.onChange((isOnline) => heard.push(isOnline))
  window.dispatchEvent(new Event('offline'))
  window.dispatchEvent(new Event('online'))
  stop()
  window.dispatchEvent(new Event('offline'))
  expect(heard).toEqual([false, true])
  expect(status.isOnline()).toBe(window.navigator.onLine)
})
