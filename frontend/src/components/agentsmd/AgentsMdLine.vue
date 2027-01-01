<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAgentsMdFromChat } from '../../composables/agentsmd/useAgentsMdFromChat'
import type { ChatItem } from '../../types/chat/chat'
import WindowIcon from '../icons/WindowIcon.vue'

/** The agent read the AGENTS.md of a host. It leads to the file. */
const props = defineProps<{ item: ChatItem }>()

const { t } = useI18n()
const openAgentsMd = useAgentsMdFromChat()
const host = computed(() => ({ id: props.item.tool, name: props.item.text }))
const words = computed(() => (props.item.state === 'removed' ? 'removed' : 'read'))
</script>

<template>
  <button
    type="button"
    name="open-agents-md"
    :title="t('agentsmd.chat.open', { name: host.name })"
    @click="openAgentsMd(host)"
  >
    <WindowIcon name="fileText" :size="14" />
    <span>{{ t(`agentsmd.chat.${words}`, { name: host.name }) }}</span>
  </button>
</template>

<style scoped>
button {
  gap: 8px;
  justify-content: flex-start;
  width: 100%;
  min-height: 28px;
  padding: 4px 8px;
  border: 0;
  border-radius: 7px;
  background: var(--surface-raised);
  font-weight: 400;
  font-size: 12px;
  text-align: left;
}

button > :first-child {
  color: var(--you);
}

span {
  min-width: 0;
  overflow-wrap: anywhere;
}
</style>
