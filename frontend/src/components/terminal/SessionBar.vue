<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { SessionTab } from '../../types/tabs/tab'
import WindowIcon from '../icons/WindowIcon.vue'
import { type TabExtension, tabActionEntries } from '../tabs/tabExtensions'
import FontSizeButtons from './FontSizeButtons.vue'

withDefaults(defineProps<{ tab: SessionTab; actions?: readonly TabExtension[] }>(), {
  actions: () => tabActionEntries,
})
const emit = defineEmits<{ disconnect: []; closeTab: [] }>()

const { t } = useI18n()
</script>

<template>
  <div class="bar">
    <span class="fact" :title="t('terminal.session.connectedAs')">
      <WindowIcon name="server" :size="14" />
      <span class="value">{{ t('terminal.session.target', { ...tab }) }}</span>
    </span>
    <span v-if="tab.endReason" class="ended" role="status">
      {{ t(`terminal.ended.${tab.endReason}`) }}
    </span>
    <span class="space" />
    <component :is="action" v-for="(action, index) in actions" :key="index" :tab="tab" />
    <FontSizeButtons />
    <button
      v-if="tab.endReason"
      type="button"
      class="quiet small"
      name="close-session-tab"
      @click="emit('closeTab')"
    >
      {{ t('terminal.session.closeTab') }}
    </button>
    <button v-else type="button" class="quiet small" name="disconnect" @click="emit('disconnect')">
      <WindowIcon name="leave" :size="15" />
      {{ t('terminal.session.disconnect') }}
    </button>
  </div>
</template>

<style scoped>
.bar {
  display: flex;
  flex: none;
  gap: 4px 6px;
  align-items: center;
  min-height: 44px;
  padding: 6px 10px;
  border-top: 1px solid var(--border);
  background: var(--surface-raised);
}

.fact {
  display: flex;
  gap: 7px;
  align-items: center;
  flex: none;
  max-width: 55%;
  height: 28px;
  padding: 0 10px;
  border-radius: 7px;
  background: var(--surface-selected);
}

.value {
  overflow: hidden;
  font: 400 12px / 1.4 var(--font-terminal);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.ended {
  overflow: hidden;
  color: var(--text-muted);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.space {
  flex: 1;
}

/* A short window gives its rows to the terminal. */
@media (max-height: 460px) {
  .bar {
    min-height: 34px;
    padding: 2px 6px;
  }
}
</style>
