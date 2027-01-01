<script setup lang="ts">
import { computed } from 'vue'
import type { AgentTeam } from '../../composables/chatagents/useAgentViews'
import type { TerminalClipboard } from '../../services/terminal/terminalClipboard'
import type { ChatItem } from '../../types/chat/chat'
import type { ChatAgentNumber } from '../../types/chatagents/chatAgent'
import AgentsMdLine from '../agentsmd/AgentsMdLine.vue'
import AgentLetter from '../chatagents/AgentLetter.vue'
import AgentOpenedCard from '../chatagents/AgentOpenedCard.vue'
import ChatCommandRow from './ChatCommandRow.vue'
import ChatQueryRow from './ChatQueryRow.vue'
import ChatToolLine from './ChatToolLine.vue'
import MarkdownText from './MarkdownText.vue'
import SentAttachments from './SentAttachments.vue'

/** One line of the chat, whatever it is. */
const props = defineProps<{
  item: ChatItem
  canShow: boolean
  /** What the connection of a line about a database is called. */
  databaseName: string
  /** The agents, when the chat has several. */
  team: AgentTeam | null
  clipboard: TerminalClipboard
}>()
const emit = defineEmits<{
  show: []
  selectAgent: [number: ChatAgentNumber]
  reopenAgent: [number: ChatAgentNumber]
}>()

/** What the user said, with the skill it begins with apart. */
const said = computed(() => {
  const { text, tool } = props.item
  const command = `/${tool}`
  const start = text.trimStart()
  if (!tool || !start.startsWith(command)) return { skill: '', rest: text }
  return { skill: command, rest: start.slice(command.length) }
})
</script>

<template>
  <div v-if="item.kind === 'user'" class="user">
    <SentAttachments v-if="item.attachments.length" :files="item.attachments" />
    <p v-if="item.text.trim()"><span v-if="said.skill" class="skill">{{ said.skill }}</span>{{ said.rest }}</p>
  </div>
  <MarkdownText v-else-if="item.kind === 'agent'" :text="item.text" :clipboard="clipboard" />
  <ChatCommandRow
    v-else-if="item.kind === 'command'"
    :item="item"
    :can-show="canShow"
    @show="emit('show')"
  />
  <ChatQueryRow
    v-else-if="item.kind === 'query'"
    :item="item"
    :can-show="canShow"
    @show="emit('show')"
  />
  <AgentLetter
    v-else-if="item.kind === 'to_agent' || item.kind === 'from_agent'"
    :item="item"
    :team="team"
    @select="emit('selectAgent', $event)"
    @reopen="emit('reopenAgent', $event)"
  />
  <AgentOpenedCard
    v-else-if="item.kind === 'opened_agent'"
    :item="item"
    :team="team"
    @select="emit('selectAgent', $event)"
  />
  <AgentsMdLine v-else-if="item.kind === 'rules'" :item="item" />
  <ChatToolLine v-else :item="item" :database-name="databaseName" />
</template>

<style scoped>
.user {
  display: grid;
  gap: 6px;
  justify-items: end;
}

.user > * {
  max-width: 88%;
}

.user p {
  padding: 8px 12px;
  border-radius: 10px 10px 3px;
  background: var(--surface-selected);
  line-height: 1.5;
  user-select: text;
  white-space: pre-wrap;
}

.skill {
  color: var(--you);
  font: 600 12px / 1.4 var(--font-terminal);
}
</style>
