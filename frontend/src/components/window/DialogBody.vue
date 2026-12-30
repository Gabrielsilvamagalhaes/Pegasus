<script setup lang="ts">
import GlassPlate from '../glass/GlassPlate.vue'

/**
 * The content of a modal dialog on its glass. It scrolls in a low window, so that the
 * dialog itself never does: see `dialog` in styles/controls.css.
 */
defineSlots<{ default(): unknown }>()
</script>

<template>
  <GlassPlate />
  <div class="dialog-body">
    <slot />
  </div>
</template>

<style scoped>
.dialog-body {
  display: flex;
  flex-direction: column;
  gap: 14px;
  position: relative;
  min-height: 0;
  padding: 20px;
  overflow: auto;
}
</style>
