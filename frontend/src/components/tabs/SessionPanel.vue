<script setup lang="ts">
import { computed } from 'vue'
import { useTabClosing } from '../../composables/files/useTabClosing'
import { injectRequired } from '../../services/injectRequired'
import { areaStyle } from '../../services/tabs/areaStyle'
import { terminalServiceKey } from '../../services/terminal/terminalService'
import { useSplitStore } from '../../stores/tabs/useSplitStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { SessionTab } from '../../types/tabs/tab'
import EditorSection from '../files/EditorSection.vue'
import WaitingPane from '../lasttabs/WaitingPane.vue'
import LostConnectionStrip from '../reconnect/LostConnectionStrip.vue'
import SessionBar from '../terminal/SessionBar.vue'
import TerminalPane from '../terminal/TerminalPane.vue'
import TerminalHeading from './TerminalHeading.vue'
import type { TabExtension } from './tabExtensions'

/** `active` is for the tab in front. Those beside it in a split are on screen too. */
const props = defineProps<{ tab: SessionTab; active: boolean; overlays: readonly TabExtension[] }>()

const service = injectRequired(terminalServiceKey)
const store = useTabStore()
const split = useSplitStore()
const closeTab = useTabClosing(service)
const isVisible = computed(() => split.isVisible(props.tab.tabId))
const hasKeyboard = computed(() => props.active && !split.isChoosing)
/** Null when the terminal has the whole workspace. */
const box = computed(() => split.boxOf(props.tab.tabId))
const isUnderStrip = computed(() => isVisible.value && split.isAlone)

/** The terminal that the user goes into is the one in front, which the rest follows. */
function onTerminalUse(): void {
  if (!hasKeyboard.value) store.activate(props.tab.tabId)
}
</script>

<template>
  <!-- Hidden, never removed: the terminal keeps its scrollback and its size. -->
  <div
    class="panel"
    :class="{ hidden: !isVisible, split: box, 'under-strip': isUnderStrip }"
    :inert="!isVisible"
    :data-panel="tab.tabId"
  >
    <!-- All but the terminal starts again with each session. -->
    <EditorSection :key="`editor ${tab.sessionId}`" :tab="tab" :active="active" />
    <!-- Its glass goes on under the bar. Those of a split are all on that of the workspace. -->
    <div
      class="terminal"
      :data-glass="box ? undefined : 'content'"
      :data-glass-join="box ? undefined : ''"
      :style="box ? areaStyle(box) : undefined"
    >
      <TerminalHeading v-if="box" :tab="tab" :focused="hasKeyboard" />
      <WaitingPane
        v-if="tab.waiting"
        :tab="tab"
        :focused="hasKeyboard && !store.covered"
        @pointerdown="onTerminalUse"
        @focusin="onTerminalUse"
      />
      <TerminalPane
        v-else
        :session-id="tab.sessionId"
        :host-id="tab.hostId"
        :focused="hasKeyboard && !store.covered"
        :ended="tab.endReason !== null"
        :resumed="tab.resumed"
        @pointerdown="onTerminalUse"
        @focusin="onTerminalUse"
      />
      <LostConnectionStrip :tab="tab" @pointerdown="onTerminalUse" @focusin="onTerminalUse" />
      <div v-if="!tab.waiting" :key="tab.sessionId" class="overlays">
        <component :is="layer" v-for="(layer, index) in overlays" :key="index" :tab="tab" />
      </div>
    </div>
    <!-- One bar for all that is on screen, about the terminal in front. -->
    <SessionBar
      :key="`bar ${tab.sessionId}`"
      :class="{ hidden: !active }"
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
  display: flex;
  flex-direction: column;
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

/* One of several terminals: its panel lies over those of the others, and lets the pointer
   through. */
.split {
  display: block;
  pointer-events: none;
}

.split > * {
  pointer-events: auto;
}

/* As tall as its box, also with a request of the agent: see ApprovalPrompt.vue. */
.split > .terminal:has(> *) {
  position: absolute;
  min-height: 0;
  padding-top: var(--pane-heading);
}

.split > .terminal > .pane-heading {
  position: absolute;
  inset: 0 0 auto;
}

.split > .terminal > .overlays {
  container: terminal-layers / inline-size;
  top: var(--pane-heading);
}

/* In a low window too, where it goes over the bar of a terminal by itself. */
.split > .terminal > .overlays > :deep(.approval) {
  bottom: 0;
  max-height: 100%;
}

.split > .bar {
  position: absolute;
  inset: auto 0 0;
}

.under-strip {
  top: var(--split-strip);
}
</style>
