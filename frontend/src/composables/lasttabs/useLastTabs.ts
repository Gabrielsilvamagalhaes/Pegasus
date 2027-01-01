import { readonly, ref } from 'vue'
import type { CredentialService } from '../../services/credentials/credentialService'
import type { HostService } from '../../services/hosts/hostService'
import type { LastTabsStorage } from '../../services/lasttabs/lastTabsStorage'
import type { TerminalService } from '../../services/terminal/terminalService'
import { useLastTabsStore } from '../../stores/lasttabs/useLastTabsStore'
import { useLastTabsKeeping } from './useLastTabsKeeping'
import { useLastTabsReopening } from './useLastTabsReopening'
import { useShownTabsConnecting } from './useShownTabsConnecting'
import { useWaitingTabConnection } from './useWaitingTabConnection'

/** What the tabs of the last time need. */
export interface LastTabsServices {
  storage: LastTabsStorage
  terminal: TerminalService
  credentials: CredentialService
  hosts: HostService
}

/** Until then nobody knows whether the window has room for terminals side by side. */
function afterLayout(): Promise<void> {
  return new Promise((resolve) => {
    requestAnimationFrame(() => requestAnimationFrame(() => resolve()))
  })
}

/**
 * Opens the tabs of the last time as the window starts, and keeps the open ones for the
 * next. Mounted once. Nothing is kept before the old ones are back, or they would be lost.
 *
 * @example useLastTabs({ storage, terminal, credentials, hosts })
 */
export function useLastTabs({ storage, terminal, credentials, hosts }: LastTabsServices): void {
  const choice = useLastTabsStore()
  const reopen = useLastTabsReopening(terminal, hosts)
  const isReopened = ref(false)
  const isLaidOut = ref(false)
  useLastTabsKeeping(storage, readonly(isReopened))
  useShownTabsConnecting(useWaitingTabConnection(terminal, credentials), readonly(isLaidOut))

  async function start(): Promise<void> {
    choice.load(storage)
    const last = storage.load()
    const names = choice.isOn && last.tabs.length > 0 ? await reopen(last) : new Map()
    if (names.size > 0) choice.explainOnce(storage)
    choice.names = names
    isReopened.value = true
    await afterLayout()
    isLaidOut.value = true
  }
  void start()
}
