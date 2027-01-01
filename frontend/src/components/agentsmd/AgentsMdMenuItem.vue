<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAgentsMdFile } from '../../composables/agentsmd/useAgentsMdFile'
import { useAgentsMdFromChat } from '../../composables/agentsmd/useAgentsMdFromChat'
import type { AgentsMdService } from '../../services/agentsmd/agentsMdService'
import type { AgentsMdHost } from '../../types/agentsmd/agentsMdFile'
import WindowIcon from '../icons/WindowIcon.vue'

/** Leads from the menu of the chat to the AGENTS.md of the host the agent works on. */
const props = defineProps<{ host: AgentsMdHost; service: AgentsMdService }>()
const emit = defineEmits<{ open: [] }>()

const { t } = useI18n()
const openAgentsMd = useAgentsMdFromChat()
const { file, failure } = useAgentsMdFile(props.service, () => props.host.id)
const note = computed(() => {
  if (failure.value) return t('agentsmd.menu.unread')
  return file.value?.text.trim() === '' ? t('agentsmd.menu.empty') : ''
})

function onItemClick(): void {
  emit('open')
  openAgentsMd(props.host)
}
</script>

<template>
  <div class="below">
    <button type="button" class="quiet" name="open-agents-md" @click="onItemClick">
      <WindowIcon name="fileText" :size="15" />
      <span class="lines">
        <span>{{ t('agentsmd.menu.open', { name: host.name }) }}</span>
        <span v-if="note" class="note">{{ note }}</span>
      </span>
    </button>
  </div>
</template>

<style scoped>
.below {
  margin-top: 6px;
  padding-top: 6px;
  border-top: 1px solid var(--border);
}

button {
  justify-content: flex-start;
  width: 100%;
  min-height: 34px;
  padding: 5px 8px;
  font-weight: 400;
  text-align: left;
}

button > :first-child {
  color: var(--text-muted);
}

.lines {
  display: grid;
  min-width: 0;
  overflow-wrap: anywhere;
}

.note {
  color: var(--text-muted);
  font-size: 12px;
}
</style>
