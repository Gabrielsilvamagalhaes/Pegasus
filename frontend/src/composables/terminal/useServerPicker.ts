import { type ComputedRef, computed, type Ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useLastConnectionStore } from '../../stores/hostcards/useLastConnectionStore'
import { useHostStore } from '../../stores/hosts/useHostStore'
import type { Host } from '../../types/hosts/host'
import { type ConnectionTarget, isFound, parseTarget, targetText } from '../hosts/hostSearch'

/** What the text of the New connection screen leads to. */
export interface ServerPicker {
  /** The saved hosts that fit, the one connected to last first. */
  hosts: ComputedRef<Host[]>
  /** The typed user@address, null when it is none or is the one of a saved host. */
  target: ComputedRef<ConnectionTarget | null>
  /** Whether no host is saved, and no other server is typed either. */
  isWithoutHosts: ComputedRef<boolean>
  emptyText: ComputedRef<string>
}

/**
 * Reads what the user typed as a search among the saved hosts, or as the target of a
 * connection that is not saved.
 *
 * @example const { hosts, target } = useServerPicker(typed)
 */
export function useServerPicker(typed: Readonly<Ref<string>>): ServerPicker {
  const { t } = useI18n()
  const store = useHostStore()
  const connections = useLastConnectionStore()
  const typedTarget = computed(() => parseTarget(typed.value))
  // A whole target means that server alone, not every host whose text holds it.
  const hosts = computed(() => {
    const target = typedTarget.value && targetText(typedTarget.value)
    const found = store.hosts.filter((host) =>
      target ? targetText(host) === target : isFound(host, typed.value),
    )
    return connections.latestFirst(found)
  })
  const target = computed(() => (hosts.value.length ? null : typedTarget.value))
  const isWithoutHosts = computed(() => store.isLoaded && !store.hosts.length && !target.value)
  return {
    hosts,
    target,
    isWithoutHosts,
    emptyText: computed(() => {
      if (isWithoutHosts.value) return t('terminal.form.noHosts')
      const isSaid = hosts.value.length || target.value || !store.hosts.length
      return isSaid ? '' : t('terminal.form.noMatch')
    }),
  }
}
