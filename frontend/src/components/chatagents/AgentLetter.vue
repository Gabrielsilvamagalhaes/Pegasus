<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ChatItem } from '../../types/chat/chat'
import type { ChatAgentNumber } from '../../types/chatagents/chatAgent'
import WindowIcon from '../icons/WindowIcon.vue'

/** A message between two agents. While the other one is open it leads there. */
const props = defineProps<{ item: ChatItem; openAgents: readonly ChatAgentNumber[] }>()
const emit = defineEmits<{ select: [number: ChatAgentNumber] }>()

const { t } = useI18n()
const isSent = computed(() => props.item.kind === 'to_agent')
const number = computed<ChatAgentNumber>(() => Number(props.item.tool))
const name = computed(() =>
  number.value ? t('chatagents.name', { number: number.value }) : t('chatagents.pegasus'),
)
const canOpen = computed(() => props.openAgents.includes(number.value))
</script>

<template>
  <article>
    <h3>
      <WindowIcon :name="isSent ? 'letterOut' : 'letterIn'" :size="13" />
      <button
        v-if="canOpen"
        type="button"
        name="open-letter-agent"
        :title="t('chatagents.letter.open', { name })"
        @click="emit('select', number)"
      >
        {{ t(isSent ? 'chatagents.letter.to' : 'chatagents.letter.from', { name }) }}
      </button>
      <template v-else>
        {{ t(isSent ? 'chatagents.letter.to' : 'chatagents.letter.from', { name }) }}
      </template>
    </h3>
    <p>{{ item.text }}</p>
  </article>
</template>

<style scoped>
article {
  position: relative;
  display: grid;
  gap: 3px;
  padding: 8px 10px;
  border: 1px solid var(--border);
  border-radius: 9px;
}

article:has(button:hover) {
  border-color: var(--field-border);
}

h3 {
  display: flex;
  gap: 6px;
  align-items: center;
  margin: 0;
  color: var(--agent);
  font: 600 12px / 1.4 var(--font-ui);
}

button {
  min-height: 0;
  padding: 0;
  border: 0;
  color: inherit;
  font: inherit;
}

/* The whole card opens the agent. */
button::after {
  position: absolute;
  border-radius: 9px;
  content: "";
  inset: 0;
}

button:focus-visible {
  outline: none;
}

button:focus-visible::after {
  outline: 2px solid var(--you);
}

button:hover:not(:disabled) {
  background: transparent;
}

p {
  line-height: 1.5;
  overflow-wrap: anywhere;
  white-space: pre-wrap;
}
</style>
