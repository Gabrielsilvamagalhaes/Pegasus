import { expect, test } from 'vitest'
import { createCoalescedSender } from '../coalescedSender'

function settle(): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve))
}

test('merges what arrives during a call and keeps order', async () => {
  const sent: string[] = []
  const finish: (() => void)[] = []
  const send = createCoalescedSender<string>({
    merge: (pending, next) => pending + next,
    send: (text) => {
      sent.push(text)
      return new Promise((resolve) => finish.push(resolve))
    },
    onFailure: () => {},
  })
  for (const key of 'abc') send(key)
  expect(sent).toEqual(['a'])
  finish[0]?.()
  await settle()
  expect(sent).toEqual(['a', 'bc'])
})

test('keeps sending after a failed call', async () => {
  const failures: unknown[] = []
  const sent: number[] = []
  const send = createCoalescedSender<number>({
    merge: (_, latest) => latest,
    send: async (value) => {
      if (value === 1) throw new Error('refused')
      sent.push(value)
    },
    onFailure: (error) => failures.push(error),
  })
  send(1)
  await settle()
  send(2)
  await settle()
  expect(failures).toEqual([new Error('refused')])
  expect(sent).toEqual([2])
})
