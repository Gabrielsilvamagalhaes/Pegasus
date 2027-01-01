import type { Component } from 'vue'
import type { Host } from '../../types/hosts/host'
import AgentAccessSection from '../agentaccess/AgentAccessSection.vue'
import AgentsMdSection from '../agentsmd/AgentsMdSection.vue'
import SavedPasswordSection from '../credentials/SavedPasswordSection.vue'
import KeyAuthSection from '../keyauth/KeyAuthSection.vue'
import PolicySection from '../policy/PolicySection.vue'
import SudoPasswordSection from '../sudo/SudoPasswordSection.vue'

/** What every section of the host form receives: null until the host is saved. */
export interface HostFormSectionProps {
  host: Host | null
}

/** What stands above all others: whether the agent may work on the host at all. */
export const hostAccessSections: readonly Component[] = [AgentAccessSection]

/**
 * Sections other features add to the connection of the host form, rendered in this
 * order, one line each. A section saves its own data through `useHostFormSection`.
 *
 * @example SavedPasswordSection,
 */
export const hostFormSections: readonly Component[] = [
  KeyAuthSection,
  SavedPasswordSection,
  SudoPasswordSection,
]

/**
 * What the agent is told and what it may do on the host, in the second column. The policy is
 * saved as the ones above, and AGENTS.md in its own editor.
 */
export const hostPolicySections: readonly Component[] = [AgentsMdSection, PolicySection]
