<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { SessionTab } from '../../types/tabs/tab'
import type { TabExtension } from './tabExtensions'

const props = defineProps<{
  tab: SessionTab
  active: boolean
  decorations: readonly TabExtension[]
}>()
const emit = defineEmits<{ activate: []; close: [] }>()

const { t } = useI18n()
const title = computed(() => props.tab.label || t('tabs.bar.target', { ...props.tab }))
</script>

<template>
  <div class="tab" :class="{ active }" :data-tab="tab.tabId">
    <button type="button" role="tab" name="activate-tab" :aria-selected="active" @click="emit('activate')">
      {{ title }}
    </button>
    <component :is="mark" v-for="(mark, index) in decorations" :key="index" :tab="tab" />
    <button
      type="button"
      name="close-tab"
      :aria-label="t('tabs.bar.close', { name: title })"
      @click="emit('close')"
    >
      {{ t('tabs.bar.closeSymbol') }}
    </button>
  </div>
</template>

<style scoped>
.tab {
  display: flex;
  gap: 4px;
  align-items: center;
  padding: 0 4px;
  border-right: 1px solid var(--border);
  border-bottom: 2px solid transparent;
  white-space: nowrap;
}

.active {
  border-bottom-color: var(--accent);
  background: var(--surface-raised);
}

button {
  padding: 5px 8px;
  border: 0;
  background: transparent;
}
</style>
