<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { SessionTab } from '../../types/tabs/tab'
import WindowIcon from '../icons/WindowIcon.vue'
import TabDetail from './TabDetail.vue'
import type { TabExtension } from './tabExtensions'

const props = defineProps<{
  tab: SessionTab
  active: boolean
  decorations: readonly TabExtension[]
}>()
const emit = defineEmits<{ activate: []; close: [] }>()

const { t } = useI18n()
const title = computed(
  () => props.tab.program?.name || props.tab.label || t('tabs.bar.target', { ...props.tab }),
)
</script>

<template>
  <div class="tab" :class="{ active }" :data-tab="tab.tabId">
    <button
      type="button"
      class="open quiet"
      role="tab"
      name="activate-tab"
      :aria-selected="active"
      @click="emit('activate')"
    >
      <span class="title">{{ title }}</span>
      <TabDetail :tab="tab" />
    </button>
    <component :is="mark" v-for="(mark, index) in decorations" :key="index" :tab="tab" />
    <button
      type="button"
      class="icon close"
      name="close-tab"
      :aria-label="t('tabs.bar.close', { name: title })"
      :title="t('tabs.bar.close', { name: title })"
      @click="emit('close')"
    >
      <WindowIcon name="close" :size="14" />
    </button>
  </div>
</template>

<style scoped>
.tab {
  position: relative;
  display: flex;
  gap: 6px;
  align-items: center;
  padding: 0 8px 0 12px;
  border-radius: var(--radius);
}

.tab:hover {
  background: color-mix(in srgb, var(--surface-selected) 50%, transparent);
}

.active,
.active:hover {
  background: var(--surface-selected);
}

/* The whole row opens the tab: what is drawn over it lets the click through. */
.open {
  display: grid;
  flex: 1;
  grid-template-columns: minmax(0, 1fr);
  gap: 0;
  min-width: 0;
  min-height: 48px;
  padding: 6px 0 6px 6px;
  font-weight: 400;
  text-align: left;
}

.open::after {
  position: absolute;
  border-radius: var(--radius);
  content: "";
  inset: 0;
}

.open:focus-visible {
  outline: none;
}

.open:focus-visible::after {
  outline: 2px solid var(--you);
  outline-offset: -2px;
}

.open:hover:not(:disabled) {
  background: transparent;
}

.title {
  max-width: 100%;
  overflow: hidden;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* Over the marks and only when wanted, so that names keep the room. */
.close {
  position: absolute;
  right: 6px;
  width: 26px;
  min-height: 26px;
  background: var(--surface-selected);
  color: var(--text);
  opacity: 0;
}

.tab:hover .close,
.tab:focus-within .close {
  opacity: 1;
}
</style>
