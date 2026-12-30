<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { type SidebarView, useSidebarStore } from '../../stores/window/useSidebarStore'

/** Chooses what the sidebar shows. */
const { t } = useI18n()
const sidebar = useSidebarStore()
const views: readonly SidebarView[] = ['sessions', 'files', 'databases']
</script>

<template>
  <fieldset class="views" data-glass-thumb :aria-label="t('window.views.title')">
    <button
      v-for="view in views"
      :key="view"
      type="button"
      class="quiet small"
      :name="`show-${view}`"
      :aria-pressed="sidebar.view === view"
      @click="sidebar.view = view"
    >
      {{ t(`window.views.${view}`) }}
    </button>
  </fieldset>
</template>

<style scoped>
.views {
  display: flex;
  flex: none;
  gap: 2px;
  margin: 0 0 8px 4px;
  padding: 2px;
  border-radius: 9px;
  background: var(--surface);
}

button {
  flex: 1;
  border-radius: 7px;
  font-size: 13px;
}

button[aria-pressed="true"] {
  background: var(--surface-selected);
}
</style>
