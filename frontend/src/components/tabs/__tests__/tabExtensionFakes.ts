import { FakeAgentTabService } from '../../../services/agenttab/__tests__/FakeAgentTabService'
import { agentTabServiceKey } from '../../../services/agenttab/agentTabService'
import { FakeCredentialService } from '../../../services/credentials/__tests__/FakeCredentialService'
import { credentialServiceKey } from '../../../services/credentials/credentialService'
import { FakeReconnectService } from '../../../services/reconnect/__tests__/FakeReconnectService'
import { reconnectServiceKey } from '../../../services/reconnect/reconnectService'

/**
 * The fakes of every service the components in `tabDecorationEntries` and
 * `tabOverlayEntries` inject, one line per service. Every test that mounts the
 * real tabs provides them, through `terminalFakes`, so a new extension breaks no
 * other feature's test. A test that drives one of the services provides its own
 * after these.
 *
 * @example const provide = { ...tabExtensionFakes(), [reconnectServiceKey as symbol]: reconnecting }
 */
export function tabExtensionFakes(): Record<symbol, object> {
  return {
    [agentTabServiceKey as symbol]: new FakeAgentTabService(),
    [credentialServiceKey as symbol]: new FakeCredentialService(),
    [reconnectServiceKey as symbol]: new FakeReconnectService(),
  }
}
