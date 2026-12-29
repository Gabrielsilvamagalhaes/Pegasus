<script setup lang="ts">
import { type Component, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { windowFrameKey } from '../services/window/windowFrame'
import { useSidebarStore } from '../stores/window/useSidebarStore'
import type { ShellRegion, ShellRegionEntry } from './shellRegions'

const props = defineProps<{ entries: readonly ShellRegionEntry[] }>()

const { t } = useI18n()
const sidebarState = useSidebarStore()
const frame = inject(windowFrameKey, null)

/** As on the title bar of the system. What is in the header keeps its own double click. */
function onHeaderDoubleClick({ target }: MouseEvent): void {
  if (target instanceof Element && !target.closest('button, section, dialog')) {
    void frame?.toggleMaximise()
  }
}

function contentOf(region: ShellRegion): Component[] {
  return props.entries.filter((entry) => entry.region === region).map((entry) => entry.content)
}

const header = contentOf('header')
const sidebar = props.entries.filter(({ region }) => region === 'sidebar')
const side = contentOf('side')
const notices = contentOf('notices')
const workspace = contentOf('workspace')
</script>

<template>
  <div class="shell">
    <!-- biome-ignore lint/a11y/noStaticElementInteractions: a title bar, whose button does the same -->
    <header v-if="header.length" data-region="header" @dblclick="onHeaderDoubleClick">
      <component :is="content" v-for="(content, index) in header" :key="index" />
    </header>
    <div class="body">
      <aside
        v-if="sidebar.length"
        data-region="sidebar"
        :class="{ hidden: sidebarState.isHidden, over: sidebarState.isOver }"
      >
        <!-- Hidden, never removed: a view keeps its place and what was typed in it. -->
        <div
          v-for="({ content, view }, index) in sidebar"
          v-show="!view || view === sidebarState.view"
          :key="index"
          class="view"
        >
          <component :is="content" />
        </div>
      </aside>
      <!-- Only over a narrow window: a click beside the sidebar takes it away. -->
      <button
        v-if="sidebarState.isOver"
        type="button"
        class="beside"
        name="uncover-terminal"
        :aria-label="t('window.uncover')"
        @click="sidebarState.uncover()"
      />
      <div class="main">
        <div v-if="notices.length" data-region="notices">
          <component :is="content" v-for="(content, index) in notices" :key="index" />
        </div>
        <main data-region="workspace">
          <component :is="content" v-for="(content, index) in workspace" :key="index" />
        </main>
      </div>
      <component :is="content" v-for="(content, index) in side" :key="index" />
    </div>
  </div>
</template>

<style scoped>
.shell,
.main {
  display: flex;
  flex-direction: column;
}

.shell {
  height: 100%;
  /* The system draws no edge around a window without its title bar. */
  border: 1px solid color-mix(in srgb, var(--border) 60%, var(--surface-raised));
}

/* What opens from a button of the header takes a row of its own under it. */
header {
  display: flex;
  flex: none;
  flex-wrap: wrap;
  gap: 6px;
  align-items: center;
  min-height: 36px;
  /* headerEdge in headerPlaces.ts. */
  padding: 4px 6px;
  /* It is the title bar too: Wails moves the window by what has this property. */
  --wails-draggable: drag;
}

header :deep(:is(button, section, dialog)) {
  --wails-draggable: no-drag;
}

header :deep(button.icon) {
  width: 28px;
  min-height: 28px;
}

/* min-* 0 lets the terminal shrink with the window instead of overflowing. */
.body {
  position: relative;
  display: flex;
  flex: 1;
  min-height: 0;
}

/* By its region: the root of what is beside the terminal gets these styles too. */
[data-region="sidebar"] {
  display: flex;
  flex: 0 0 264px;
  flex-direction: column;
  gap: 4px;
  min-height: 0;
  padding: 0 0 8px 8px;
  overflow: hidden auto;
}

/* Its content takes its place in the sidebar itself. */
.view {
  display: contents;
}

[data-region="sidebar"].hidden,
.beside {
  display: none;
}

/* What is beside the terminal gives way before it gets narrower than this. */
.main {
  flex: 1 1 360px;
  min-width: 360px;
  margin: 0 8px 8px;
  overflow: hidden;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--surface);
}

main {
  flex: 1;
  min-height: 0;
}

/* The width of narrowWindow in useSidebarStore.ts. */
@media (max-width: 760px) {
  [data-region="sidebar"] {
    display: none;
  }

  [data-region="sidebar"].over {
    position: absolute;
    z-index: 50;
    inset: 0 auto 0 0;
    display: flex;
    width: 280px;
    padding-right: 8px;
    border-right: 1px solid var(--border);
    background: var(--surface-raised);
  }

  .beside {
    position: absolute;
    z-index: 49;
    inset: 0;
    display: block;
    border: 0;
    border-radius: 0;
    background: rgb(18 22 31 / 60%);
  }

  .main {
    min-width: 0;
    margin: 0;
    border-width: 1px 0 0;
    border-radius: 0;
  }
}
</style>

<!-- Not scoped: the panels belong to the features whose buttons are in the header. -->
<style>
.header-panel {
  flex: 1 0 100%;
  order: 1;
  min-width: 0;
  max-height: 45vh;
  padding: 12px 14px;
  overflow-y: auto;
  border: 1px solid var(--border);
  border-radius: 10px;
}
</style>
