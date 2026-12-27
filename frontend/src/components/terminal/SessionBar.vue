<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { TerminalSession } from '../../composables/terminal/useTerminalConnection'

defineProps<{ session: TerminalSession }>()
const emit = defineEmits<{ disconnect: []; startOver: [] }>()

const { t } = useI18n()
</script>

<template>
  <div class="bar">
    <span class="target">{{ t('terminal.session.target', { ...session.target }) }}</span>
    <template v-if="session.endReason">
      <span role="status">{{ t(`terminal.ended.${session.endReason}`) }}</span>
      <button type="button" @click="emit('startOver')">{{ t('terminal.session.startOver') }}</button>
    </template>
    <button v-else type="button" @click="emit('disconnect')">
      {{ t('terminal.session.disconnect') }}
    </button>
  </div>
</template>

<style scoped>
.bar {
  display: flex;
  gap: 12px;
  align-items: center;
  padding: 6px 10px;
  border-bottom: 1px solid var(--border);
  background: var(--surface-raised);
}

.target {
  flex: 1;
  overflow: hidden;
  font-family: var(--font-terminal);
  text-overflow: ellipsis;
  white-space: nowrap;
}

button {
  padding: 4px 10px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: transparent;
}
</style>
