<script setup lang="ts">
import { useTabClosing } from '../../composables/files/useTabClosing'
import { injectRequired } from '../../services/injectRequired'
import { terminalServiceKey } from '../../services/terminal/terminalService'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { SessionTab } from '../../types/tabs/tab'
import EditorSection from '../files/EditorSection.vue'
import SessionBar from '../terminal/SessionBar.vue'
import TerminalPane from '../terminal/TerminalPane.vue'
import type { TabExtension } from './tabExtensions'

defineProps<{ tab: SessionTab; active: boolean; overlays: readonly TabExtension[] }>()

const service = injectRequired(terminalServiceKey)
const store = useTabStore()
const closeTab = useTabClosing(service)
</script>

<template>
  <!-- Hidden, never removed: the terminal keeps its scrollback and its size. -->
  <div class="panel" :class="{ hidden: !active }" :inert="!active" :data-panel="tab.tabId">
    <EditorSection :tab="tab" :active="active" />
    <!-- Its glass goes on under the bar. -->
    <div class="terminal" data-glass="content" data-glass-join>
      <TerminalPane
        :session-id="tab.sessionId"
        :host-id="tab.hostId"
        :focused="active && !store.covered"
      />
      <div class="overlays">
        <component :is="layer" v-for="(layer, index) in overlays" :key="index" :tab="tab" />
      </div>
    </div>
    <SessionBar
      :tab="tab"
      @disconnect="service.close(tab.sessionId)"
      @close-tab="closeTab(tab.tabId)"
    />
  </div>
</template>

<style scoped>
.panel {
  position: absolute;
  display: flex;
  flex-direction: column;
  inset: 0;
}

.hidden {
  visibility: hidden;
}

.terminal {
  position: relative;
  flex: 1;
  min-height: 0;
}

/* Above the z-indexes xterm uses, without blocking the terminal where empty. */
.overlays {
  position: absolute;
  z-index: 10;
  inset: 0;
  pointer-events: none;
}

.overlays > :deep(*) {
  pointer-events: auto;
}
</style>
