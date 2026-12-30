<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useUncoveredTerminal } from '../../composables/window/useUncoveredTerminal'
import { narrowWindow, useSidebarStore } from '../../stores/window/useSidebarStore'
import PegasusMark from '../icons/PegasusMark.vue'
import WindowIcon from '../icons/WindowIcon.vue'

const { t } = useI18n()
const sidebar = useSidebarStore()
useUncoveredTerminal()

function onSidebarClick(): void {
  sidebar.toggle(window.matchMedia(narrowWindow).matches)
}
</script>

<template>
  <div class="start">
  <PegasusMark class="mark" data-opening-goal :size="20" :label="t('window.name')" />
  <!-- A click leaves the focus where it is, as in the terminal. -->
  <button
    type="button"
    class="icon"
    name="toggle-sidebar"
    data-glass="cap"
    :aria-label="t('window.sidebar')"
    :title="t('window.sidebar')"
    @mousedown.prevent
    @click="onSidebarClick"
  >
    <WindowIcon name="sidebar" :size="17" />
  </button>
  </div>
</template>

<style scoped>
/* As wide as the sidebar, so that the search starts where the terminal does. */
.start {
  display: flex;
  flex: 0 0 258px;
  gap: 6px;
  align-items: center;
}

.mark {
  margin-left: 6px;
}

/* The width of narrowWindow in useSidebarStore.ts. */
@media (max-width: 760px) {
  .start {
    flex-basis: auto;
  }
}
</style>
