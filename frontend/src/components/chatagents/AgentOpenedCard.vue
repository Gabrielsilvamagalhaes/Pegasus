<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useEngineText } from '../../composables/chat/useEngineText'
import type { AgentTeam } from '../../composables/chatagents/useAgentViews'
import type { ChatItem } from '../../types/chat/chat'
import type { ChatAgentNumber } from '../../types/chatagents/chatAgent'
import AgentCard from './AgentCard.vue'

/** An agent that another one opened, with what it answers with and its first work. */
const props = defineProps<{ item: ChatItem; team: AgentTeam | null }>()
const emit = defineEmits<{ select: [number: ChatAgentNumber] }>()

const { t } = useI18n()
const engineText = useEngineText()
/** 0 until it has one, and when it did not open. */
const number = computed<ChatAgentNumber>(() => Number(props.item.tool))
const name = computed(() => t('chatagents.name', { number: number.value }))
const title = computed(() => {
  if (number.value) return t('chatagents.opened.title', { name: name.value })
  return t(props.item.state === 'running' ? 'chatagents.opened.now' : 'chatagents.opened.failed')
})
const isOpen = computed(() => props.team?.views.some((view) => view.number === number.value))
</script>

<template>
  <AgentCard
    icon="plus"
    :title="title"
    :opens="isOpen ? t('chatagents.letter.open', { name }) : ''"
    :text="item.text"
    @select="emit('select', number)"
  >
    <template #aside>
      <span v-if="number" class="engine">{{ engineText(item.engine) }}</span>
    </template>
  </AgentCard>
</template>

<style scoped>
.engine {
  margin-left: auto;
  overflow: hidden;
  color: var(--text-muted);
  font-weight: 400;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
