import { useDockerPanelStore } from '../../stores/docker/useDockerPanelStore'
import { useSettingsStore } from '../../stores/settings/useSettingsStore'
import { useSplitStore } from '../../stores/tabs/useSplitStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import { useViewTabStore } from '../../stores/tabs/useViewTabStore'
import { useChatPanelStore } from '../../stores/window/useChatPanelStore'
import { usePanelStore } from '../../stores/window/usePanelStore'
import { narrowWindow, useSidebarStore } from '../../stores/window/useSidebarStore'
import type { SplitShortcut } from '../../types/shortcuts/shortcut'
import { newPaneId } from '../../types/tabs/split'
import type { TabId } from '../../types/tabs/tab'
import { useViewClosing } from '../tabs/useViewClosing'
import type { WindowShortcutRuns } from './useWindowShortcuts'

/** The tabs as the sidebar lists them: those of the sessions and then the views. */
function useListedTabs(): () => { isInFront: boolean; show(): void }[] {
  const store = useTabStore()
  const split = useSplitStore()
  const viewTabs = useViewTabStore()
  return () => [
    ...split.groups
      .flat()
      .filter((tabId) => tabId !== newPaneId)
      .map((tabId) => ({
        isInFront: tabId === store.activeTabId && !store.activeViewId,
        show: () => store.activate(tabId),
      })),
    ...viewTabs.views.map(({ viewId }) => ({
      isInFront: viewId === store.activeViewId,
      show: () => store.showView(viewId),
    })),
  ]
}

/** Shows the tab `step` places from the one in front, around the ends. */
function useTabStep(): (step: 1 | -1) => void {
  const listed = useListedTabs()
  return (step) => {
    const tabs = listed()
    const shown = tabs.findIndex((tab) => tab.isInFront)
    // Without a tab in front the next one is the first, and the one before it the last.
    const from = shown < 0 && step < 0 ? 0 : shown
    tabs[(from + step + tabs.length) % tabs.length]?.show()
  }
}

/** Closes what is in front: never a session that the settings or a view hides. */
function useFrontClosing(closeTab: (tabId: TabId) => void): () => void {
  const tabs = useTabStore()
  const closeView = useViewClosing()
  const settings = useSettingsStore()
  const split = useSplitStore()
  return () => {
    if (settings.isOpen) settings.close()
    else if (tabs.activeViewId) closeView(tabs.activeViewId)
    else if (split.isChoosing) split.cancelNewPane()
    else if (tabs.activeTabId) closeTab(tabs.activeTabId)
  }
}

/** The keys of the terminals side by side. They do nothing while something covers these. */
function useSplitRuns(): Record<SplitShortcut, () => void> {
  const tabs = useTabStore()
  const split = useSplitStore()
  const uncovered = (run: () => void) => () => {
    if (!tabs.covered) run()
  }
  return {
    splitRight: uncovered(split.openNewPane),
    enlarge: uncovered(split.toggleEnlarged),
    paneLeft: uncovered(() => split.goTo('left')),
    paneRight: uncovered(() => split.goTo('right')),
    paneUp: uncovered(() => split.goTo('up')),
    paneDown: uncovered(() => split.goTo('down')),
  }
}

/**
 * What the shortcuts of the window do: the same as its buttons.
 *
 * @example useWindowShortcuts(useWindowActions({ closeTab, hasDocker: true }))
 */
export function useWindowActions(parts: {
  closeTab(tabId: TabId): void
  hasDocker: boolean
}): WindowShortcutRuns {
  const tabs = useTabStore()
  const panels = usePanelStore()
  const settings = useSettingsStore()
  const sidebar = useSidebarStore()
  const chat = useChatPanelStore()
  const docker = useDockerPanelStore()
  const showTabBy = useTabStep()
  return {
    search: () => {
      panels.isSearchOpen = true
    },
    settings: () => settings.open(),
    sidebar: () => sidebar.toggle(window.matchMedia(narrowWindow).matches),
    chat: () => chat.toggle(),
    docker: () => parts.hasDocker && docker.toggle(),
    dictate: () => chat.dictate(),
    newConnection: () => tabs.showNewConnection(),
    closeTab: useFrontClosing(parts.closeTab),
    nextTab: () => showTabBy(1),
    previousTab: () => showTabBy(-1),
    ...useSplitRuns(),
  }
}
