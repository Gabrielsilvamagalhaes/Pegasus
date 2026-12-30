<script setup lang="ts">
import { storeToRefs } from 'pinia'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useShortcutStore } from '../../stores/shortcuts/useShortcutStore'
import { usePanelStore } from '../../stores/window/usePanelStore'
import WindowIcon from '../icons/WindowIcon.vue'
import SearchDialog from './SearchDialog.vue'

const { t } = useI18n()
const { isSearchOpen: isOpen } = storeToRefs(usePanelStore())
const shortcuts = useShortcutStore()
const keys = computed(() => shortcuts.bindings.search[0] ?? '')
</script>

<template>
  <button type="button" name="open-search" data-glass="cap" :aria-label="t('search.open')" @click="isOpen = true">
    <WindowIcon name="search" />
    <span>{{ t('search.open') }}</span>
    <kbd v-if="keys">{{ keys }}</kbd>
  </button>
  <SearchDialog v-if="isOpen" @close="isOpen = false" />
</template>

<style scoped>
/* From zero: it gives way before anything in the header, above all the button that
   stops the agent, goes to a second row. */
button {
  flex: 1 1 0;
  max-width: 380px;
  gap: 10px;
  justify-content: flex-start;
  min-width: 0;
  min-height: 28px;
  overflow: hidden;
  margin-right: auto;
  padding: 0 10px 0 13px;
  border-color: transparent;
  background: var(--surface);
  color: var(--text-muted);
  font-weight: 400;
}

span {
  flex: 1;
  overflow: hidden;
  text-align: left;
  text-overflow: ellipsis;
  white-space: nowrap;
}

kbd {
  font: 400 12px / 1.4 var(--font-terminal);
}

@media (max-width: 1000px) {
  kbd {
    display: none;
  }
}

/* The width of narrowWindow in useSidebarStore.ts. */
@media (max-width: 760px) {
  button {
    flex: none;
    justify-content: center;
    width: 32px;
    margin: 0 auto 0 0;
    padding: 0;
    border-color: transparent;
    background: transparent;
  }

  span,
  kbd {
    display: none;
  }
}
</style>
