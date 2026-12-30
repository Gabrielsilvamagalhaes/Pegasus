<script setup lang="ts">
import { computed, provide } from 'vue'
import GlassGround from './components/glass/GlassGround.vue'
import { isGlassShownKey } from './services/glass/isGlassShown'
import { useThemeStore } from './stores/themes/useThemeStore'
import { shellRegionEntries } from './views/shellRegions'
import WindowShell from './views/WindowShell.vue'

const themes = useThemeStore()
const isGlass = computed(() => themes.shown.material === 'glass')
provide(isGlassShownKey, isGlass)
</script>

<template>
  <GlassGround v-if="isGlass" />
  <WindowShell :entries="shellRegionEntries" />
</template>
