<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ChatItem } from '../../types/chat/chat'
import PegasusMark from '../icons/PegasusMark.vue'

/** A command of the agent, which leads to the terminal it ran in. */
const props = defineProps<{ item: ChatItem; canShow: boolean }>()
const emit = defineEmits<{ show: [] }>()

const { t } = useI18n()
const hasFailed = computed(() => props.item.state === 'done' && props.item.exitCode !== 0)
/** Nothing is said about a command that went well. */
const note = computed(() => {
  const { state, exitCode } = props.item
  if (state !== 'done') return t(`chat.states.${state}`)
  return hasFailed.value ? t('chat.command.exitCode', { code: exitCode ?? '?' }) : ''
})
const line = computed(() => props.item.text.replace(/\s+/g, ' '))
</script>

<template>
  <button
    type="button"
    class="command"
    name="show-command"
    :disabled="!canShow"
    :title="item.text"
    :aria-label="t('chat.command.show', { command: line, note })"
    @click="emit('show')"
  >
    <PegasusMark class="mark" :size="13" simple />
    <span class="line">{{ line }}</span>
    <span v-if="note" class="note" :class="{ failed: hasFailed }">{{ note }}</span>
  </button>
</template>

<style scoped>
.command {
  gap: 8px;
  justify-content: flex-start;
  width: 100%;
  min-height: 28px;
  padding: 0 8px;
  border: 0;
  border-radius: 7px;
  background: var(--surface-raised);
  font-weight: 400;
}

/* A closed terminal leads nowhere, but what ran there is still to be read. */
.command:disabled {
  opacity: 1;
}

.mark {
  color: var(--agent);
}

.line {
  flex: 1;
  overflow: hidden;
  font: 400 12px / 1.4 var(--font-terminal);
  text-align: left;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.note {
  flex: none;
  color: var(--text-muted);
  font-size: 12px;
}

.failed {
  color: var(--danger);
}
</style>
