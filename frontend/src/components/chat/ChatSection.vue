<script setup lang="ts">
import { inject } from 'vue'
import { useAgentPlaces } from '../../composables/chatagents/useAgentPlaces'
import { agentAccessServiceKey } from '../../services/agentaccess/agentAccessService'
import { approvalServiceKey } from '../../services/approval/approvalService'
import { attachmentServiceKey } from '../../services/chat/attachmentService'
import { chatEngineStorageKey } from '../../services/chat/chatEngineStorage'
import { chatServiceKey } from '../../services/chat/chatService'
import { agentPlacesStorageKey } from '../../services/chatagents/agentPlacesStorage'
import { agentsBarStorageKey } from '../../services/chatagents/agentsBarStorage'
import { chatAgentsServiceKey } from '../../services/chatagents/chatAgentsService'
import { claudeCodeServiceKey } from '../../services/claudecode/claudeCodeService'
import { policyServiceKey } from '../../services/policy/policyService'
import { terminalClipboardKey } from '../../services/terminal/terminalClipboard'
import { useChatPanelStore } from '../../stores/window/useChatPanelStore'
import ChatFrame from './ChatFrame.vue'
import ChatPanel from './ChatPanel.vue'

// Optional: a window built without the services shows no chat and still works.
const service = inject(chatServiceKey, null)
const claudeCode = inject(claudeCodeServiceKey, null)
const approvals = inject(approvalServiceKey, null)
const access = inject(agentAccessServiceKey, null)
const clipboard = inject(terminalClipboardKey, null)
const attachments = inject(attachmentServiceKey, null)
const engineStorage = inject(chatEngineStorageKey, null)
const policies = inject(policyServiceKey, null)
const agents = inject(chatAgentsServiceKey, null)
const agentsBar = inject(agentsBarStorageKey, null)
const agentPlaces = inject(agentPlacesStorageKey, null)
const panel = useChatPanelStore()
// Here and not in the panel, which the user can close.
if (agentPlaces && agents) useAgentPlaces(agentPlaces, agents)
</script>

<template>
  <!-- Closing it ends neither the answer nor what was typed: both are in useChatStore. -->
  <ChatFrame v-if="panel.isOpen && service && claudeCode && approvals && access && clipboard">
    <ChatPanel
      :service="service"
      :attachment-service="attachments"
      :engine-storage="engineStorage"
      :claude-code="claudeCode"
      :approvals="approvals"
      :access="access"
      :policies="policies"
      :agents="agents"
      :agents-bar="agentsBar"
      :clipboard="clipboard"
    />
  </ChatFrame>
</template>
