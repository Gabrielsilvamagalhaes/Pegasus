import { ref, type WatchHandle, watch } from 'vue'
import { windowEdgeOf } from '../../services/window/windowEdgeOf'
import type { WindowEdgeService } from '../../services/window/windowEdgeService'
import { useThemeStore } from '../../stores/themes/useThemeStore'

/** The part of a MediaQueryList this composable uses. */
export interface NarrowQuery {
  matches: boolean
  addEventListener(type: 'change', listener: () => void): void
}

/**
 * Gives the window the edge of its theme now, and again with each theme and when the window
 * gets narrow or wide. It lasts as long as the window, as the painting of the theme does.
 *
 * @example useWindowEdge(service, window.matchMedia(narrowWindow))
 */
export function useWindowEdge(service: WindowEdgeService, narrow: NarrowQuery): WatchHandle {
  const store = useThemeStore()
  const isNarrow = ref(narrow.matches)
  narrow.addEventListener('change', () => {
    isNarrow.value = narrow.matches
  })
  return watch(
    () => windowEdgeOf(store.shown, isNarrow.value),
    (edge, before) => {
      if (edge.radius === before?.radius && edge.line === before.line) return
      service.setEdge(edge).catch((failure: unknown) => {
        console.warn(JSON.stringify({ event: 'window_edge_failed', reason: String(failure) }))
      })
    },
    { immediate: true },
  )
}
