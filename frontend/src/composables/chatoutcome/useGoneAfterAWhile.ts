import { onScopeDispose, type WatchSource, watch } from 'vue'

const tick = 1000

/**
 * Calls `leave` once the user had `seconds` to see what `shown` returns, and starts over
 * when that is another one. Time in a window without the focus does not count, nor while
 * `isHeld` says that the user is at it.
 *
 * @example useGoneAfterAWhile(() => store.told, 10, isPointedAt, store.dismiss)
 */
export function useGoneAfterAWhile(
  shown: WatchSource<unknown>,
  seconds: number,
  isHeld: () => boolean,
  leave: () => void,
): void {
  let timer: ReturnType<typeof setInterval> | undefined
  const stop = () => clearInterval(timer)
  function start(): void {
    let left = seconds
    timer = setInterval(() => {
      if (!document.hasFocus() || isHeld()) return
      left -= 1
      if (left > 0) return
      stop()
      leave()
    }, tick)
  }
  watch(
    shown,
    (now) => {
      stop()
      if (now) start()
    },
    { immediate: true },
  )
  onScopeDispose(stop)
}
