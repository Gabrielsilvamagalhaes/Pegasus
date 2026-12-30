<script setup lang="ts">
import { computed, inject, provide } from 'vue'
import GlassGround from './components/glass/GlassGround.vue'
import { useWindowOpening } from './composables/opening/useWindowOpening'
import { approvalServiceKey } from './services/approval/approvalService'
import { isGlassShownKey } from './services/glass/isGlassShown'
import { windowOpeningKey } from './services/opening/windowOpening'
import { useThemeStore } from './stores/themes/useThemeStore'
import { shellRegionEntries } from './views/shellRegions'
import WindowShell from './views/WindowShell.vue'

const themes = useThemeStore()
const isGlass = computed(() => themes.shown.material === 'glass')
provide(isGlassShownKey, isGlass)
useWindowOpening(inject(windowOpeningKey, null), inject(approvalServiceKey, null))
</script>

<template>
  <GlassGround v-if="isGlass" />
  <WindowShell :entries="shellRegionEntries" />
</template>
