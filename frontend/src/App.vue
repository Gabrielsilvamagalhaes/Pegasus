<script setup lang="ts">
import { shellRegionEntries } from './views/shellRegions'
import WindowShell from './views/WindowShell.vue'
</script>

<template>
  <WindowShell :entries="shellRegionEntries" />
</template>
