import type { Component } from 'vue'
import ActivityMenu from '../components/activity/ActivityMenu.vue'
import ChatSection from '../components/chat/ChatSection.vue'
import ChatOutcomeSection from '../components/chatoutcome/ChatOutcomeSection.vue'
import CredentialLayer from '../components/credentials/CredentialLayer.vue'
import CredentialNotice from '../components/credentials/CredentialNotice.vue'
import DatabaseEditorLayer from '../components/database/DatabaseEditorLayer.vue'
import DatabaseSection from '../components/database/DatabaseSection.vue'
import QueryBookDialogs from '../components/database/QueryBookDialogs.vue'
import UnappliedChangesDialog from '../components/database/UnappliedChangesDialog.vue'
import DockerSection from '../components/docker/DockerSection.vue'
import FilesSection from '../components/files/FilesSection.vue'
import UnsavedTabDialog from '../components/files/UnsavedTabDialog.vue'
import HostKeyPrompt from '../components/hostkey/HostKeyPrompt.vue'
import HostList from '../components/hosts/HostList.vue'
import HostWorkspaceLayer from '../components/hosts/HostWorkspaceLayer.vue'
import SigningNotice from '../components/keyauth/SigningNotice.vue'
import LastTabsNote from '../components/lasttabs/LastTabsNote.vue'
import PanelsMenu from '../components/panels/PanelsMenu.vue'
import PanicControl from '../components/panic/PanicControl.vue'
import SearchSection from '../components/search/SearchSection.vue'
import ServerAlertSection from '../components/serveralert/ServerAlertSection.vue'
import SettingsLayer from '../components/settings/SettingsLayer.vue'
import SettingsRow from '../components/settings/SettingsRow.vue'
import WindowShortcuts from '../components/shortcuts/WindowShortcuts.vue'
import SystemdSection from '../components/systemd/SystemdSection.vue'
import CloseWindowDialog from '../components/tabs/CloseWindowDialog.vue'
import TabBar from '../components/tabs/TabBar.vue'
import ViewLayer from '../components/tabs/ViewLayer.vue'
import TerminalWorkspace from '../components/terminal/TerminalWorkspace.vue'
import UpdateSection from '../components/update/UpdateSection.vue'
import SidebarViews from '../components/window/SidebarViews.vue'
import WindowControls from '../components/window/WindowControls.vue'
import WindowStart from '../components/window/WindowStart.vue'
import type { SidebarView } from '../stores/window/useSidebarStore'

/** The parts of the window a feature can put content in. `side` is right of the terminal. */
export type ShellRegion = 'header' | 'sidebar' | 'notices' | 'workspace' | 'side'

/** One component placed in one region. */
export interface ShellRegionEntry {
  region: ShellRegion
  content: Component
  /** In the sidebar: the view this belongs to. Without one it shows in all of them. */
  view?: SidebarView
}

/**
 * Everything the window shows. A feature adds one line here and keeps the rest
 * in its own files (docs/adr/0001). Entries of a region render in this order.
 *
 * @example { region: 'sidebar', content: HostList },
 */
export const shellRegionEntries: readonly ShellRegionEntry[] = [
  { region: 'workspace', content: TerminalWorkspace },
  { region: 'workspace', content: ViewLayer },
  { region: 'workspace', content: HostWorkspaceLayer },
  { region: 'workspace', content: DatabaseEditorLayer },
  { region: 'workspace', content: SettingsLayer },
  { region: 'workspace', content: HostKeyPrompt },
  { region: 'workspace', content: CredentialLayer },
  { region: 'header', content: WindowStart },
  { region: 'header', content: SearchSection },
  { region: 'header', content: ActivityMenu },
  { region: 'header', content: PanelsMenu },
  { region: 'header', content: PanicControl },
  { region: 'header', content: WindowControls },
  { region: 'sidebar', content: SidebarViews },
  { region: 'sidebar', content: TabBar, view: 'sessions' },
  { region: 'sidebar', content: HostList, view: 'sessions' },
  { region: 'sidebar', content: FilesSection, view: 'files' },
  { region: 'sidebar', content: DatabaseSection, view: 'databases' },
  { region: 'sidebar', content: SettingsRow },
  { region: 'sidebar', content: UpdateSection },
  { region: 'side', content: ChatSection },
  { region: 'side', content: DockerSection },
  { region: 'side', content: SystemdSection },
  { region: 'notices', content: CloseWindowDialog },
  { region: 'notices', content: WindowShortcuts },
  { region: 'notices', content: LastTabsNote },
  { region: 'notices', content: SigningNotice },
  { region: 'notices', content: CredentialNotice },
  { region: 'notices', content: ServerAlertSection },
  { region: 'notices', content: ChatOutcomeSection },
  { region: 'notices', content: UnsavedTabDialog },
  { region: 'notices', content: UnappliedChangesDialog },
  { region: 'notices', content: QueryBookDialogs },
]
