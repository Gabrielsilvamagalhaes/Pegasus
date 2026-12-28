import type { Component } from 'vue'
import AgentClientsSection from '../components/agentclients/AgentClientsSection.vue'
import ApprovalSection from '../components/approval/ApprovalSection.vue'
import AuditSection from '../components/audit/AuditSection.vue'
import ClaudeCodeSection from '../components/claudecode/ClaudeCodeSection.vue'
import CredentialLayer from '../components/credentials/CredentialLayer.vue'
import CredentialNotice from '../components/credentials/CredentialNotice.vue'
import HostKeyPrompt from '../components/hostkey/HostKeyPrompt.vue'
import HostList from '../components/hosts/HostList.vue'
import HostWorkspaceLayer from '../components/hosts/HostWorkspaceLayer.vue'
import PanicControl from '../components/panic/PanicControl.vue'
import CloseWindowDialog from '../components/tabs/CloseWindowDialog.vue'
import TabBar from '../components/tabs/TabBar.vue'
import TerminalWorkspace from '../components/terminal/TerminalWorkspace.vue'

/** The parts of the window a feature can put content in. */
export type ShellRegion = 'header' | 'sidebar' | 'tabs' | 'workspace'

/** One component placed in one region. */
export interface ShellRegionEntry {
  region: ShellRegion
  content: Component
}

/**
 * Everything the window shows. A feature adds one line here and keeps the rest
 * in its own files (docs/adr/0001). Entries of a region render in this order.
 *
 * @example { region: 'sidebar', content: HostList },
 */
export const shellRegionEntries: readonly ShellRegionEntry[] = [
  { region: 'workspace', content: TerminalWorkspace },
  { region: 'sidebar', content: HostList },
  { region: 'workspace', content: HostWorkspaceLayer },
  { region: 'tabs', content: TabBar },
  { region: 'tabs', content: CloseWindowDialog },
  { region: 'header', content: PanicControl },
  { region: 'header', content: ClaudeCodeSection },
  { region: 'header', content: AgentClientsSection },
  { region: 'header', content: AuditSection },
  { region: 'header', content: ApprovalSection },
  { region: 'workspace', content: HostKeyPrompt },
  { region: 'workspace', content: CredentialLayer },
  { region: 'tabs', content: CredentialNotice },
]
