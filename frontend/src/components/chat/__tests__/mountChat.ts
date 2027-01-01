import { flushPromises, mount } from '@vue/test-utils'
import { ref } from 'vue'
import { createTranslations } from '../../../locales/createTranslations'
import { FakeAgentAccessService } from '../../../services/agentaccess/__tests__/FakeAgentAccessService'
import { agentAccessServiceKey } from '../../../services/agentaccess/agentAccessService'
import { FakeAgentsMdService } from '../../../services/agentsmd/__tests__/FakeAgentsMdService'
import { agentsMdServiceKey } from '../../../services/agentsmd/agentsMdService'
import { FakeApprovalService } from '../../../services/approval/__tests__/FakeApprovalService'
import { approvalServiceKey } from '../../../services/approval/approvalService'
import type { FakeAttachmentService } from '../../../services/chat/__tests__/FakeAttachmentService'
import { FakeChatEngineStorage } from '../../../services/chat/__tests__/FakeChatEngineStorage'
import { FakeChatService } from '../../../services/chat/__tests__/FakeChatService'
import { attachmentServiceKey } from '../../../services/chat/attachmentService'
import { chatEngineStorageKey } from '../../../services/chat/chatEngineStorage'
import { chatServiceKey } from '../../../services/chat/chatService'
import type { FakeChatAgentsService } from '../../../services/chatagents/__tests__/FakeChatAgentsService'
import { chatAgentsServiceKey } from '../../../services/chatagents/chatAgentsService'
import { FakeClaudeCodeService } from '../../../services/claudecode/__tests__/FakeClaudeCodeService'
import { claudeCodeServiceKey } from '../../../services/claudecode/claudeCodeService'
import type { FakeDatabaseService } from '../../../services/database/__tests__/FakeDatabaseService'
import { databaseServiceKey } from '../../../services/database/databaseService'
import type { FakeDictationService } from '../../../services/dictation/__tests__/FakeDictationService'
import { dictationServiceKey } from '../../../services/dictation/dictationService'
import { isGlassShownKey } from '../../../services/glass/isGlassShown'
import { savedHosts } from '../../../services/hosts/__tests__/hostFixtures'
import { FakePolicyService } from '../../../services/policy/__tests__/FakePolicyService'
import { policyServiceKey } from '../../../services/policy/policyService'
import { FakeTakeoverService } from '../../../services/takeover/__tests__/FakeTakeoverService'
import { takeoverServiceKey } from '../../../services/takeover/takeoverService'
import { FakeTerminalClipboard } from '../../../services/terminal/__tests__/FakeTerminalClipboard'
import { FakeTerminalService } from '../../../services/terminal/__tests__/FakeTerminalService'
import { liveSession } from '../../../services/terminal/__tests__/liveSessionFixture'
import { terminalClipboardKey } from '../../../services/terminal/terminalClipboard'
import { FakeLinkOpener } from '../../../services/window/__tests__/FakeLinkOpener'
import { linkOpenerKey } from '../../../services/window/linkOpener'
import { useHostStore } from '../../../stores/hosts/useHostStore'
import { useTabStore } from '../../../stores/tabs/useTabStore'
import { useChatPanelStore } from '../../../stores/window/useChatPanelStore'
import ChatSection from '../ChatSection.vue'

/** The services of a chat that is ready: connected, signed in, and allowed on host "b". */
export function chatServices() {
  return {
    chat: new FakeChatService(),
    /** Null as in a window without the experiment. */
    agents: null as FakeChatAgentsService | null,
    /** Null as in a window without dictation. */
    dictation: null as FakeDictationService | null,
    /** Null as in a window that attaches no files. */
    attachments: null as FakeAttachmentService | null,
    /** Null as in a window without databases. */
    databases: null as FakeDatabaseService | null,
    engines: new FakeChatEngineStorage(),
    claudeCode: new FakeClaudeCodeService({ state: 'registered' }),
    approvals: new FakeApprovalService(),
    access: new FakeAgentAccessService(['b']),
    policies: new FakePolicyService(),
    agentsMd: new FakeAgentsMdService(),
    takeover: new FakeTakeoverService(),
    clipboard: new FakeTerminalClipboard(),
    links: new FakeLinkOpener(),
    isGlass: ref(false),
  }
}

/** Opens tabs of the hosts "b" (web-1, in front) and "a" (db-1). */
export function openTabs() {
  const terminal = new FakeTerminalService()
  const tabs = useTabStore()
  useHostStore().hosts = savedHosts()
  const web = tabs.adopt(terminal, liveSession('s-web', { hostId: 'b', label: 'web-1' }))
  const db = tabs.adopt(terminal, liveSession('s-db', { hostId: 'a', label: 'db-1' }))
  tabs.activate(web)
  return { tabs, web, db }
}

/** Mounts the open chat in the document, where it can have the focus. */
export async function mountChat(services = chatServices()) {
  useChatPanelStore().show()
  const wrapper = mount(ChatSection, {
    attachTo: document.body,
    global: {
      plugins: [createTranslations()],
      provide: {
        [chatServiceKey as symbol]: services.chat,
        [chatAgentsServiceKey as symbol]: services.agents,
        [dictationServiceKey as symbol]: services.dictation,
        [attachmentServiceKey as symbol]: services.attachments,
        [databaseServiceKey as symbol]: services.databases,
        [chatEngineStorageKey as symbol]: services.engines,
        [claudeCodeServiceKey as symbol]: services.claudeCode,
        [approvalServiceKey as symbol]: services.approvals,
        [agentAccessServiceKey as symbol]: services.access,
        [policyServiceKey as symbol]: services.policies,
        [agentsMdServiceKey as symbol]: services.agentsMd,
        [takeoverServiceKey as symbol]: services.takeover,
        [terminalClipboardKey as symbol]: services.clipboard,
        [linkOpenerKey as symbol]: services.links,
        [isGlassShownKey as symbol]: services.isGlass,
      },
    },
  })
  await flushPromises()
  const field = () => wrapper.get<HTMLTextAreaElement>('[name=chat-message]')
  const write = async (text: string) => {
    await field().setValue(text)
    await field().trigger('keydown', { key: 'Enter' })
    await flushPromises()
  }
  return { wrapper, field, write, ...services }
}
