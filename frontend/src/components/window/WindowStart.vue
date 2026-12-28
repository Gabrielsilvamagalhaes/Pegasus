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
  <PegasusMark class="mark" :size="24" :label="t('window.name')" />
  <!-- A click leaves the focus where it is, as in the terminal. -->
  <button
    type="button"
    class="icon"
    name="toggle-sidebar"
    :aria-label="t('window.sidebar')"
    :title="t('window.sidebar')"
    @mousedown.prevent
    @click="onSidebarClick"
  >
    <WindowIcon name="sidebar" :size="17" />
  </button>
</template>

<style scoped>
.mark {
  margin-left: 6px;
}
</style>
