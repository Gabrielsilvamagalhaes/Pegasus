<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useAgentNames } from '../../composables/chatagents/useAgentNames'
import type { ChatAgentNumber } from '../../types/chatagents/chatAgent'

/** Says which agents came back with an earlier chat, until the user writes. */
defineProps<{ agents: readonly ChatAgentNumber[] }>()

const { t } = useI18n()
const namesOf = useAgentNames()
</script>

<template>
  <p role="status">{{ t('chatagents.returning.back', { names: namesOf(agents) }) }}</p>
</template>

<style scoped>
p {
  flex: none;
  margin: 0 10px 8px;
  padding: 8px 10px;
  border: 1px solid var(--border);
  border-radius: 9px;
  line-height: 1.5;
}
</style>
