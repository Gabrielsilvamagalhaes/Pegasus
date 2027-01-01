<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ChatItem } from '../../types/chat/chat'

/** Something the agent did besides running a command, in plain words. */
const props = defineProps<{ item: ChatItem; databaseName: string }>()

const { t, te } = useI18n()
const words = computed(() => {
  const { tool, text: file } = props.item
  const key = te(`chat.tools.${tool}`) ? `chat.tools.${tool}` : 'chat.tools.other'
  return t(key, { file, tool, name: props.databaseName })
})
const note = computed(() => {
  const { state } = props.item
  return state === 'done' || state === 'running' ? '' : ` (${t(`chat.states.${state}`)})`
})
</script>

<template>
  <p>{{ words }}{{ note }}</p>
</template>

<style scoped>
p {
  color: var(--text-muted);
  font-size: 12px;
  overflow-wrap: anywhere;
}
</style>
