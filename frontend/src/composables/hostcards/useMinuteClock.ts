import { onScopeDispose, type Ref, ref } from 'vue'

/**
 * The time in milliseconds since 1970, told again every minute, for texts such as
 * "2 minutes ago".
 *
 * @example const now = useMinuteClock()
 */
export function useMinuteClock(): Readonly<Ref<number>> {
  const now = ref(Date.now())
  const timer = setInterval(() => {
    now.value = Date.now()
  }, 60_000)
  onScopeDispose(() => clearInterval(timer))
  return now
}
