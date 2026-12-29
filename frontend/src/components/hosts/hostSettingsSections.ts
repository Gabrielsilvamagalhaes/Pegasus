import type { Component } from 'vue'
import type { Host } from '../../types/hosts/host'
import CommandHistorySection from '../commandhistory/CommandHistorySection.vue'
import ForwardSettingsSection from '../forward/ForwardSettingsSection.vue'
import HostKeySettings from '../hostkey/HostKeySettings.vue'
import ShellIntegrationSection from '../shellintegration/ShellIntegrationSection.vue'

/** What every settings section receives. */
export interface HostSettingsSectionProps {
  host: Host
}

/**
 * Sections other features add to the settings of a saved host, rendered in
 * this order below the form, one line each. They act on their own, not on Save.
 *
 * @example HostKeySettings,
 */
export const hostSettingsSections: readonly Component[] = [
  ForwardSettingsSection,
  HostKeySettings,
  ShellIntegrationSection,
  CommandHistorySection,
]
