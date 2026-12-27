/**
 * Returns a function that sends values one call at a time. Values that arrive
 * during a call are merged and go out together in the next one. This keeps
 * order, which concurrent Wails calls do not, and stops a slow backend from
 * piling calls up.
 *
 * @example
 * const sendSize = createCoalescedSender<TerminalSize>({
 *   merge: (_, latest) => latest,
 *   send: (size) => service.resize(id, size),
 *   onFailure: reportFailure,
 * })
 */
export function createCoalescedSender<Value>(options: {
  merge: (pending: Value, next: Value) => Value
  send: (value: Value) => Promise<void>
  onFailure: (error: unknown) => void
}): (value: Value) => void {
  let pending: { value: Value } | null = null
  let sending = false

  async function drain(): Promise<void> {
    sending = true
    while (pending) {
      const { value } = pending
      pending = null
      await options.send(value).catch(options.onFailure)
    }
    sending = false
  }

  return (value) => {
    pending = { value: pending ? options.merge(pending.value, value) : value }
    if (!sending) void drain()
  }
}
