import { type ComputedRef, computed, type Ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useHostStore } from '../../stores/hosts/useHostStore'
import type { Host, HostId } from '../../types/hosts/host'
import type { PickerOption } from '../../types/picker/pickerOption'
import { type ConnectionTarget, isFound, parseTarget, targetText } from '../hosts/hostSearch'

/** What the text of the New connection screen leads to. */
export interface ServerPicker {
  /** The saved hosts that fit. */
  options: ComputedRef<PickerOption[]>
  /** The typed user@address, null when it is none or is the one of a saved host. */
  target: ComputedRef<ConnectionTarget | null>
  emptyText: ComputedRef<string>
  /** Connects to a saved host. */
  pick(option: PickerOption): void
}

/**
 * Reads what the user typed as a search among the saved hosts, or as the target of a
 * connection that is not saved.
 *
 * @example const { options, target } = useServerPicker(typed, allowed)
 */
export function useServerPicker(
  typed: Readonly<Ref<string>>,
  allowed: Readonly<Ref<ReadonlySet<HostId>>>,
): ServerPicker {
  const { t } = useI18n()
  const store = useHostStore()
  const typedTarget = computed(() => parseTarget(typed.value))
  // A whole target means that server alone, not every host whose text holds it.
  const found = computed(() => {
    const target = typedTarget.value && targetText(typedTarget.value)
    return store.hosts.filter((host) =>
      target ? targetText(host) === target : isFound(host, typed.value),
    )
  })
  const optionOf = (host: Host): PickerOption => ({
    key: `host-${host.id}`,
    title: host.name,
    detail: targetText(host),
    notes: [
      host.tags.join(', '),
      allowed.value.has(host.id) ? t('agentaccess.allowed') : '',
    ].filter(Boolean),
  })
  const target = computed(() => (found.value.length ? null : typedTarget.value))
  return {
    options: computed(() => found.value.map(optionOf)),
    target,
    emptyText: computed(() => {
      if (found.value.length || target.value) return ''
      return t(store.hosts.length ? 'terminal.form.noMatch' : 'terminal.form.noHosts')
    }),
    pick: ({ key }) => {
      const host = found.value.find(({ id }) => `host-${id}` === key)
      if (host) store.requestConnect(host)
    },
  }
}
