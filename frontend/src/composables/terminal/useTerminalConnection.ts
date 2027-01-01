import { type Ref, readonly, ref, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { TabId } from '../../types/tabs/tab'
import type { PasswordLogin } from '../../types/terminal/terminal'
import { useAwaitedTab } from '../tabs/useAwaitedTab'
import type { OpenSessionTab } from '../tabs/useOpenSessionTab'

/** The state of the connection form. */
export interface TerminalConnection {
  connecting: Readonly<Ref<boolean>>
  failure: Readonly<Ref<CallFailure | null>>
  /** Opens a tab, shown only if the user did nothing meanwhile and nothing covers it. */
  connect(login: PasswordLogin): Promise<void>
}

type FormState = { connecting: Ref<boolean>; failure: ShallowRef<CallFailure | null> }

/** Shows the new tab only if the user did nothing since asking for it. */
function useFormConnector(
  openTab: OpenSessionTab,
  show: (tabId: TabId) => void,
  { connecting, failure }: FormState,
) {
  const tabs = useTabStore()
  const awaitTab = useAwaitedTab()
  return async (login: PasswordLogin): Promise<void> => {
    connecting.value = true
    failure.value = null
    const isStillAwaited = awaitTab()
    try {
      const tabId = await openTab(login)
      if (isStillAwaited() && !tabs.covered) show(tabId)
    } catch (error) {
      failure.value = readCallFailure(error)
    } finally {
      isStillAwaited()
      connecting.value = false
    }
  }
}

/**
 * Connects what the form submits. The password goes straight on and is not kept. `show`
 * puts the new tab on screen, and by itself it takes the whole area.
 *
 * @example const { connect } = useTerminalConnection(useOpenSessionTab(service))
 */
export function useTerminalConnection(
  openTab: OpenSessionTab,
  show: (tabId: TabId) => void = useTabStore().activate,
): TerminalConnection {
  const connecting = ref(false)
  const failure = shallowRef<CallFailure | null>(null)
  return {
    connecting: readonly(connecting),
    failure: readonly(failure) as Readonly<Ref<CallFailure | null>>,
    connect: useFormConnector(openTab, show, { connecting, failure }),
  }
}
