import { watchUserGestures } from '../../services/tabs/userGestures'
import { useTabStore } from '../../stores/tabs/useTabStore'

/**
 * Starts waiting for a tab the user just asked for. Call the result once, when
 * the request settles: it says whether the user is still waiting, having done
 * nothing since. Only then may the tab show itself, if nothing covers it.
 *
 * @example const isStillAwaited = awaitTab(); await openTab(login); if (isStillAwaited()) activate()
 */
export function useAwaitedTab(target: EventTarget = window): () => () => boolean {
  const tabs = useTabStore()
  return () => {
    const selections = tabs.selections
    const untouched = watchUserGestures(target)
    return () => untouched() && tabs.selections === selections
  }
}
