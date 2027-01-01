import { type ComputedRef, computed } from 'vue'
import { type AreaStyle, areaStyle } from '../../services/tabs/areaStyle'
import { useHostStore } from '../../stores/hosts/useHostStore'
import { useSplitStore } from '../../stores/tabs/useSplitStore'
import { newPaneId } from '../../types/tabs/split'

/**
 * Where the layers of a host that is connecting go when a new pane waits for it: over that
 * pane alone, under its name, so that the other terminals stay in view. Null when they
 * take the whole workspace.
 *
 * @example const place = useNewPaneLayer(); // <div class="host-layer" :style="place ?? {}">
 */
export function useNewPaneLayer(): ComputedRef<AreaStyle | null> {
  const hosts = useHostStore()
  const split = useSplitStore()
  return computed(() => {
    const box = split.boxes.panes.get(newPaneId)
    if (!box || split.isAlone || !hosts.requested) return null
    const { left, top, width, height } = areaStyle(box)
    return {
      left,
      top: `calc(${top} + var(--pane-heading))`,
      width,
      height: `calc(${height} - var(--pane-heading))`,
    }
  })
}
