import { type ComputedRef, computed, onScopeDispose, shallowRef, watch } from 'vue'
import type { ServerAlertService } from '../../services/serveralert/serverAlertService'
import { useTabStore } from '../../stores/tabs/useTabStore'
import { monitoringViewId } from '../../stores/tabs/useViewTabStore'
import type { ServerAlert } from '../../types/serveralert/serverAlert'
import { useServerAlerts } from './useServerAlerts'

/** The alert that the window tells of. */
export interface RaisedAlert {
  /** The oldest that the user has not seen, or null. */
  raised: ComputedRef<ServerAlert | null>
  /** The user has seen it. */
  dismiss(): void
}

const keyOf = ({ server, metric, mountedOn }: ServerAlert) =>
  `${monitoringViewId(server)} ${metric} ${mountedOn}`

/**
 * Follows the alerts that are new, one at a time. One that is over goes by itself, and so
 * does one of a server whose monitoring is in front: it says the same.
 *
 * @example const { raised, dismiss } = useRaisedAlert(service)
 */
export function useRaisedAlert(service: ServerAlertService): RaisedAlert {
  const tabs = useTabStore()
  const alerts = useServerAlerts(service)
  const unseen = shallowRef<string[]>([])
  const raised = computed(() => {
    const isUnseen = (key: string) => alerts.value.find((alert) => keyOf(alert) === key)
    return unseen.value.map(isUnseen).find((alert) => alert) ?? null
  })

  onScopeDispose(
    service.onRaised((news) => {
      unseen.value = [...new Set([...unseen.value, ...news.map(keyOf)])]
    }),
  )
  watch([unseen, () => tabs.activeViewId], ([keys, viewId]) => {
    const left = viewId ? keys.filter((key) => !key.startsWith(`${viewId} `)) : keys
    if (left.length < keys.length) unseen.value = left
  })
  // An alert that is over and comes again is told of again only when it is raised again.
  watch(alerts, (now) => {
    const live = new Set(now.map(keyOf))
    const left = unseen.value.filter((key) => live.has(key))
    if (left.length < unseen.value.length) unseen.value = left
  })
  return {
    raised,
    dismiss: () => {
      const seen = raised.value && keyOf(raised.value)
      unseen.value = unseen.value.filter((key) => key !== seen)
    },
  }
}
