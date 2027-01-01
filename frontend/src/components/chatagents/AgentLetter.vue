<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { AgentTeam } from '../../composables/chatagents/useAgentViews'
import type { ChatItem } from '../../types/chat/chat'
import type { ChatAgentNumber } from '../../types/chatagents/chatAgent'
import AgentCard from './AgentCard.vue'

/** A message between two agents, which says so when it reached nobody. */
const props = defineProps<{ item: ChatItem; team: AgentTeam | null }>()
const emit = defineEmits<{
  select: [number: ChatAgentNumber]
  reopen: [number: ChatAgentNumber]
}>()

const { t } = useI18n()
const isSent = computed(() => props.item.kind === 'to_agent')
const number = computed<ChatAgentNumber>(() => Number(props.item.tool))
const name = computed(() =>
  number.value ? t('chatagents.name', { number: number.value }) : t('chatagents.pegasus'),
)
const isOpen = computed(() => props.team?.views.some((view) => view.number === number.value))
const isClosed = computed(() => props.team?.closed.includes(number.value))
const isRefused = computed(() => isSent.value && props.item.state === 'failed')
const refusal = computed(() => {
  if (isClosed.value) return t('chatagents.letter.refusedClosed', { name: name.value })
  if (isOpen.value) return t('chatagents.letter.refused')
  return t('chatagents.letter.refusedNotOpen', { name: name.value })
})
</script>

<template>
  <AgentCard
    :icon="isSent ? 'letterOut' : 'letterIn'"
    :title="t(isSent ? 'chatagents.letter.to' : 'chatagents.letter.from', { name })"
    :opens="isOpen ? t('chatagents.letter.open', { name }) : ''"
    :text="item.text"
    @select="emit('select', number)"
  >
    <div v-if="isRefused" class="refusal">
      <strong>{{ refusal }}</strong>
      <button
        v-if="isClosed"
        type="button"
        class="small"
        name="reopen-agent"
        @click="emit('reopen', number)"
      >
        {{ t('chatagents.letter.reopen', { name }) }}
      </button>
    </div>
  </AgentCard>
</template>

<style scoped>
.refusal {
  display: flex;
  flex-wrap: wrap;
  gap: 6px 10px;
  align-items: center;
  margin-top: 3px;
}

strong {
  font-weight: 600;
}
</style>
