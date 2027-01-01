import { FakeAgentTabService } from '../../../services/agenttab/__tests__/FakeAgentTabService'
import { agentTabServiceKey } from '../../../services/agenttab/agentTabService'
import {
  approvalRequest,
  FakeApprovalService,
} from '../../../services/approval/__tests__/FakeApprovalService'
import { approvalServiceKey } from '../../../services/approval/approvalService'
import { FakeChatService } from '../../../services/chat/__tests__/FakeChatService'
import {
  chatAgent,
  FakeChatAgentsService,
} from '../../../services/chatagents/__tests__/FakeChatAgentsService'
import { chatAgentsServiceKey } from '../../../services/chatagents/chatAgentsService'
import { FakeCommandStatusService } from '../../../services/commandstatus/__tests__/FakeCommandStatusService'
import { commandStatusServiceKey } from '../../../services/commandstatus/commandStatusService'
import { FakeCredentialService } from '../../../services/credentials/__tests__/FakeCredentialService'
import { credentialServiceKey } from '../../../services/credentials/credentialService'
import {
  FakeFolderCopyService,
  folderCopy,
} from '../../../services/foldercopy/__tests__/FakeFolderCopyService'
import { folderCopyServiceKey } from '../../../services/foldercopy/folderCopyService'
import { FakeReconnectService } from '../../../services/reconnect/__tests__/FakeReconnectService'
import { reconnectServiceKey } from '../../../services/reconnect/reconnectService'
import { FakeServerPortsService } from '../../../services/serverports/__tests__/FakeServerPortsService'
import { serverPortsServiceKey } from '../../../services/serverports/serverPortsService'
import { FakeShareService } from '../../../services/share/__tests__/FakeShareService'
import { shareServiceKey } from '../../../services/share/shareService'
import { FakeSudoService } from '../../../services/sudo/__tests__/FakeSudoService'
import { sudoServiceKey } from '../../../services/sudo/sudoService'
import {
  FakeTakeoverService,
  userControl,
} from '../../../services/takeover/__tests__/FakeTakeoverService'
import { takeoverServiceKey } from '../../../services/takeover/takeoverService'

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
    [approvalServiceKey as symbol]: new FakeApprovalService([
      approvalRequest('ls', { sessionId: 'agent-a-null' }),
    ]),
    [chatAgentsServiceKey as symbol]: new FakeChatAgentsService(new FakeChatService(), [
      chatAgent(1, { sessions: ['agent-a-null'] }),
    ]),
    [commandStatusServiceKey as symbol]: new FakeCommandStatusService([
      { sessionId: 'agent-a-null', waiting: true },
    ]),
    [credentialServiceKey as symbol]: new FakeCredentialService(),
    [folderCopyServiceKey as symbol]: new FakeFolderCopyService([
      folderCopy({ sessionId: 'agent-a-null' }),
    ]),
    [reconnectServiceKey as symbol]: new FakeReconnectService(),
    [serverPortsServiceKey as symbol]: new FakeServerPortsService(),
    [shareServiceKey as symbol]: new FakeShareService(),
    [sudoServiceKey as symbol]: new FakeSudoService([
      { sessionId: 'agent-a-null', state: 'missing' },
    ]),
    [takeoverServiceKey as symbol]: new FakeTakeoverService([
      userControl({ sessionId: 'user-a-null' }),
    ]),
  }
}
