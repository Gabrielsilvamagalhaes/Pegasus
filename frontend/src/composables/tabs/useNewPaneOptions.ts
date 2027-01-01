import { type ComputedRef, computed, type Ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { tabsIn } from '../../services/tabs/splitLayout'
import { useHostStore } from '../../stores/hosts/useHostStore'
import { useSplitStore } from '../../stores/tabs/useSplitStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { Host } from '../../types/hosts/host'
import type { PickerOption } from '../../types/picker/pickerOption'
import { type ConnectionTarget, targetText } from '../hosts/hostSearch'
import { hasWords } from '../search/useWindowSearch'
import { useServerPicker } from '../terminal/useServerPicker'
import { useOwnTabName, useTabName } from './useTabName'

/** What can open in a new pane. */
export interface NewPaneOptions {
  /** Another terminal on the same server, then the other open tabs, then the hosts. */
  options: ComputedRef<PickerOption[]>
  /** A typed server that is not saved. Its password is asked. */
  target: ComputedRef<ConnectionTarget | null>
  emptyText: ComputedRef<string>
  pick(option: PickerOption): void
}

const anotherKey = 'another'

/** One more terminal on the server of the tab in front. */
function useAnotherTerminal(typed: Ref<string>) {
  const { t } = useI18n()
  const tabs = useTabStore()
  const hosts = useHostStore()
  const host = computed(() => hosts.hosts.find(({ id }) => id === tabs.activeTab?.hostId) ?? null)
  const option = computed<PickerOption | null>(() => {
    const tab = tabs.activeTab
    if (!tab) return null
    const name = tab.label || targetText(tab)
    const title = t('split.newPane.another', { name })
    return { key: anotherKey, icon: 'plus', title, detail: tab.label ? targetText(tab) : '' }
  })
  function open(): void {
    if (host.value) hosts.requestConnect(host.value)
    // A server that is not saved has no saved password either, so it is typed again.
    else if (tabs.activeTab) typed.value = targetText(tabs.activeTab)
  }
  return { host, option, open }
}

/** The open tabs that are not on screen. Picking one moves it here. */
function useMovableTabs() {
  const { t } = useI18n()
  const tabs = useTabStore()
  const split = useSplitStore()
  const nameOf = useTabName()
  const ownNameOf = useOwnTabName()
  return computed(() => {
    const shown = split.shown ? tabsIn(split.shown) : []
    return tabs.tabs
      .filter(({ tabId }) => !shown.includes(tabId))
      .map(
        (tab): PickerOption => ({
          key: tab.tabId,
          icon: 'terminal',
          title: nameOf(tab),
          detail: tab.customName && ownNameOf(tab),
          notes: [t('split.newPane.moves')],
        }),
      )
  })
}

function hostOption(host: Host): PickerOption {
  return {
    key: `host-${host.id}`,
    icon: 'server',
    title: host.name,
    detail: targetText(host),
    notes: [host.tags.join(', ')].filter(Boolean),
  }
}

/**
 * Lists what can open in the new pane of a split, by what the user typed.
 *
 * @example const { options, pick } = useNewPaneOptions(typed)
 */
export function useNewPaneOptions(typed: Ref<string>): NewPaneOptions {
  const split = useSplitStore()
  const store = useHostStore()
  const servers = useServerPicker(typed)
  const another = useAnotherTerminal(typed)
  const movable = useMovableTabs()
  const options = computed(() => {
    if (servers.target.value) return []
    const open = [...(another.option.value ? [another.option.value] : []), ...movable.value]
    const hosts = servers.hosts.value
      .filter(({ id }) => id !== another.host.value?.id)
      .map(hostOption)
    return [...open.filter((option) => hasWords(option, typed.value)), ...hosts]
  })
  return {
    options,
    target: servers.target,
    emptyText: computed(() => (options.value.length ? '' : servers.emptyText.value)),
    pick: ({ key, icon }) => {
      if (key === anotherKey) return another.open()
      if (icon === 'terminal') return split.arrive(key)
      const host = servers.hosts.value.find(({ id }) => `host-${id}` === key)
      if (host) store.requestConnect(host)
    },
  }
}
