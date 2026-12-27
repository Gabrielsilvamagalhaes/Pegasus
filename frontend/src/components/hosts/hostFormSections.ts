import type { Component } from 'vue'
import type { Host } from '../../types/hosts/host'
import AgentAccessSection from '../agentaccess/AgentAccessSection.vue'
import SavedPasswordSection from '../credentials/SavedPasswordSection.vue'
import KeyAuthSection from '../keyauth/KeyAuthSection.vue'
import SudoPasswordSection from '../sudo/SudoPasswordSection.vue'

/** What every section of the host form receives: null until the host is saved. */
export interface HostFormSectionProps {
  host: Host | null
}

/**
 * Sections other features add to the host form, rendered in this order, one
 * line each. A section saves its own data through `useHostFormSection`.
 *
 * @example SavedPasswordSection,
 */
export const hostFormSections: readonly Component[] = [
  KeyAuthSection,
  AgentAccessSection,
  SavedPasswordSection,
  SudoPasswordSection,
]
