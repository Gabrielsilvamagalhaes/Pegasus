import { type ComputedRef, computed } from 'vue'
import { useAgentsMdStore } from '../../stores/agentsmd/useAgentsMdStore'
import { useCredentialStore } from '../../stores/credentials/useCredentialStore'
import { useSecretEntryStore } from '../../stores/credentials/useSecretEntryStore'
import { useDatabaseStore } from '../../stores/database/useDatabaseStore'
import { useHostStore } from '../../stores/hosts/useHostStore'
import { useSettingsStore } from '../../stores/settings/useSettingsStore'

/**
 * Whether the editor of a host, its AGENTS.md or a database, the settings, a connection being made or a question for a secret lies
 * over the workspace. What is under it must not take the keyboard.
 *
 * @example const isHostInFront = useHostLayerCover()
 */
export function useHostLayerCover(): ComputedRef<boolean> {
  const hosts = useHostStore()
  const agentsMd = useAgentsMdStore()
  const databases = useDatabaseStore()
  const credentials = useCredentialStore()
  const entries = useSecretEntryStore()
  const settings = useSettingsStore()
  return computed(
    () =>
      settings.isOpen ||
      hosts.editing !== null ||
      agentsMd.opened !== null ||
      databases.editing !== null ||
      hosts.panelHost !== null ||
      credentials.current !== null ||
      entries.covers,
  )
}
