import { type Ref, readonly, ref, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { PasswordLogin } from '../../types/terminal/terminal'
import type { OpenSessionTab } from '../tabs/useOpenSessionTab'

/** The state of the connection form. */
export interface TerminalConnection {
  connecting: Readonly<Ref<boolean>>
  failure: Readonly<Ref<CallFailure | null>>
  /** Opens a tab, shown unless the user moved to another one meanwhile. */
  connect(login: PasswordLogin): Promise<void>
}

/**
 * Connects what the form submits. The password goes straight on and is not kept.
 *
 * @example const { connect } = useTerminalConnection(useOpenSessionTab(service))
 */
export function useTerminalConnection(openTab: OpenSessionTab): TerminalConnection {
  const tabs = useTabStore()
  const connecting = ref(false)
  const failure = shallowRef<CallFailure | null>(null)

  async function connect(login: PasswordLogin): Promise<void> {
    connecting.value = true
    failure.value = null
    try {
      const tabId = await openTab(login)
      if (tabs.activeTabId === null) tabs.activate(tabId)
    } catch (error) {
      failure.value = readCallFailure(error)
    } finally {
      connecting.value = false
    }
  }

  return {
    connecting: readonly(connecting),
    failure: readonly(failure) as Readonly<Ref<CallFailure | null>>,
    connect,
  }
}
