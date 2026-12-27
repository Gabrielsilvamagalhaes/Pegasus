<script setup lang="ts">
import type { Component } from 'vue'
import type { ShellRegion, ShellRegionEntry } from './shellRegions'

const props = defineProps<{ entries: readonly ShellRegionEntry[] }>()

function contentOf(region: ShellRegion): Component[] {
  return props.entries.filter((entry) => entry.region === region).map((entry) => entry.content)
}

const header = contentOf('header')
const sidebar = contentOf('sidebar')
const tabs = contentOf('tabs')
const workspace = contentOf('workspace')
</script>

<template>
  <div class="shell">
    <header v-if="header.length" data-region="header">
      <component :is="content" v-for="(content, index) in header" :key="index" />
    </header>
    <div class="body">
      <aside v-if="sidebar.length" data-region="sidebar">
        <component :is="content" v-for="(content, index) in sidebar" :key="index" />
      </aside>
      <div class="main">
        <div v-if="tabs.length" data-region="tabs">
          <component :is="content" v-for="(content, index) in tabs" :key="index" />
        </div>
        <main data-region="workspace">
          <component :is="content" v-for="(content, index) in workspace" :key="index" />
        </main>
      </div>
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
}

/* min-* 0 lets the terminal shrink with the window instead of overflowing. */
.body {
  display: flex;
  flex: 1;
  min-height: 0;
}

.main {
  flex: 1;
  min-width: 0;
}

main {
  flex: 1;
  min-height: 0;
}
</style>
