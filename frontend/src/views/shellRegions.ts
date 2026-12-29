import type { Component } from 'vue'
import ApprovalSection from '../components/approval/ApprovalSection.vue'
import AuditSection from '../components/audit/AuditSection.vue'
import ChatSection from '../components/chat/ChatSection.vue'
import ChatToggle from '../components/chat/ChatToggle.vue'
import ClaudeCodeSection from '../components/claudecode/ClaudeCodeSection.vue'
import CredentialLayer from '../components/credentials/CredentialLayer.vue'
import CredentialNotice from '../components/credentials/CredentialNotice.vue'
import DockerSection from '../components/docker/DockerSection.vue'
import DockerToggle from '../components/docker/DockerToggle.vue'
import FilesSection from '../components/files/FilesSection.vue'
import UnsavedTabDialog from '../components/files/UnsavedTabDialog.vue'
import HostKeyPrompt from '../components/hostkey/HostKeyPrompt.vue'
import HostList from '../components/hosts/HostList.vue'
import HostWorkspaceLayer from '../components/hosts/HostWorkspaceLayer.vue'
import PanicControl from '../components/panic/PanicControl.vue'
import SearchSection from '../components/search/SearchSection.vue'
import CloseWindowDialog from '../components/tabs/CloseWindowDialog.vue'
import TabBar from '../components/tabs/TabBar.vue'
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
  { region: 'workspace', content: HostWorkspaceLayer },
  { region: 'workspace', content: HostKeyPrompt },
  { region: 'workspace', content: CredentialLayer },
  { region: 'header', content: WindowStart },
  { region: 'header', content: SearchSection },
  { region: 'header', content: ApprovalSection },
  { region: 'header', content: AuditSection },
  { region: 'header', content: ChatToggle },
  { region: 'header', content: DockerToggle },
  { region: 'header', content: PanicControl },
  { region: 'header', content: WindowControls },
  { region: 'sidebar', content: SidebarViews },
  { region: 'sidebar', content: TabBar, view: 'sessions' },
  { region: 'sidebar', content: HostList, view: 'sessions' },
  { region: 'sidebar', content: FilesSection, view: 'files' },
  { region: 'sidebar', content: ClaudeCodeSection },
  { region: 'sidebar', content: UpdateSection },
  { region: 'side', content: ChatSection },
  { region: 'side', content: DockerSection },
  { region: 'notices', content: CloseWindowDialog },
  { region: 'notices', content: CredentialNotice },
  { region: 'notices', content: UnsavedTabDialog },
]
