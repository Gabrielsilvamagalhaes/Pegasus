import { type ComputedRef, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useHostStore } from '../../stores/hosts/useHostStore'
import { useSettingsStore } from '../../stores/settings/useSettingsStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import { useViewTabStore } from '../../stores/tabs/useViewTabStore'
import { useChatPanelStore } from '../../stores/window/useChatPanelStore'
import type { PickerOption } from '../../types/picker/pickerOption'
import type { SessionTab } from '../../types/tabs/tab'
import { isFound, targetText } from '../hosts/hostSearch'

/** Something the search can do. */
export interface SearchResult extends PickerOption {
  run(): void
}

/** What the window can do beside tabs and hosts. None of them stops or allows an agent. */
function useSearchActions(): () => SearchResult[] {
  const { t } = useI18n()
  const tabs = useTabStore()
  const hosts = useHostStore()
  const views = useViewTabStore()
  const chat = useChatPanelStore()
  const settings = useSettingsStore()
  return () => [
    { key: 'new-tab', icon: 'plus', title: t('tabs.bar.new'), run: tabs.showNewConnection },
    {
      key: 'add-host',
      icon: 'plus',
      title: t('hosts.list.add'),
      run: () => hosts.openEditor(null),
    },
    {
      key: 'approvals',
      icon: 'check',
      title: t('activity.approvals.title'),
      run: () => views.open({ kind: 'approvals' }),
    },
    {
      key: 'audit',
      icon: 'log',
      title: t('activity.audit.title'),
      run: () => views.open({ kind: 'audit' }),
    },
    { key: 'chat', icon: 'chat', title: t('chat.title'), run: chat.show },
    {
      key: 'claude-code',
      icon: 'claude',
      title: t('claudecode.title'),
      run: () => settings.open('agents'),
    },
    {
      key: 'preferences',
      icon: 'gear',
      title: t('settings.search.preferences'),
      run: () => settings.open('preferences'),
    },
    {
      key: 'appearance',
      icon: 'gear',
      title: t('settings.search.appearance'),
      run: () => settings.open('appearance'),
    },
    {
      key: 'shortcuts',
      icon: 'gear',
      title: t('settings.search.shortcuts'),
      run: () => settings.open('shortcuts'),
    },
  ]
}

const ownName = (tab: SessionTab) => tab.program?.name || tab.label || targetText(tab)

/** What its title leaves out. A tab with a name of the user is found by its server too. */
function detailOf(tab: SessionTab): string {
  const target = targetText(tab)
  const names = tab.customName ? [ownName(tab), target] : [ownName(tab) === target ? '' : target]
  return [...new Set(names)].join(' ')
}

function useTabResults(): () => SearchResult[] {
  const { t } = useI18n()
  const store = useTabStore()
  return () =>
    store.tabs.map((tab) => ({
      key: tab.tabId,
      icon: 'terminal',
      title: tab.customName || ownName(tab),
      detail: detailOf(tab),
      notes: [t('search.openTab')],
      run: () => store.activate(tab.tabId),
    }))
}

/**
 * Whether every word typed is in the title or the detail of an option.
 *
 * @example hasWords({ key: 'a', title: 'web-1' }, 'web') // true
 */
export function hasWords({ title, detail = '' }: PickerOption, typed: string): boolean {
  const text = `${title} ${detail}`.toLowerCase()
  return typed
    .toLowerCase()
    .split(/\s+/)
    .every((word) => text.includes(word))
}

/**
 * Finds open tabs, saved hosts and actions of the window by what the user typed, in this
 * order. Each result knows what picking it does.
 *
 * @example const results = useWindowSearch(() => typed.value); results.value[0]?.run()
 */
export function useWindowSearch(typed: () => string): ComputedRef<SearchResult[]> {
  const hosts = useHostStore()
  const tabResults = useTabResults()
  const actions = useSearchActions()
  const hostResults = () =>
    hosts.hosts
      .filter((host) => isFound(host, typed()))
      .map(
        (host): SearchResult => ({
          key: `host-${host.id}`,
          icon: 'server',
          title: host.name,
          detail: targetText(host),
          notes: host.tags,
          run: () => hosts.requestConnect(host),
        }),
      )
  const withWords = (results: SearchResult[]) =>
    results.filter((result) => hasWords(result, typed()))
  return computed(() => [...withWords(tabResults()), ...hostResults(), ...withWords(actions())])
}
