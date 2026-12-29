<script setup lang="ts">
import { useTopModalDialog } from '../../composables/panic/useTopModalDialog'

/**
 * Keeps a part of the header usable under a modal dialog, which makes all outside
 * it inert: the part moves into the dialog and keeps its place on screen. No dialog
 * has to know of it (issue #17).
 */
defineProps<{
  /** What the part takes in the header, which stays free meanwhile. */
  width: number
  /** From the right edge of the window. */
  right: number
}>()
defineSlots<{ default(): unknown }>()

const dialog = useTopModalDialog()
</script>

<template>
  <Teleport :to="dialog ?? 'body'" :disabled="!dialog">
    <div
      class="part"
      :class="{ 'over-modal': dialog }"
      :style="dialog ? { right: `${right}px`, maxWidth: `calc(100% - ${right + 8}px)` } : {}"
    >
      <slot />
    </div>
  </Teleport>
  <!-- Its room in the header stays, so nothing there moves behind the dialog. -->
  <div v-if="dialog" class="room" :style="{ width: `${width}px` }" />
</template>

<style scoped>
/* What is in it takes its places in the header. */
.part {
  display: contents;
}

.room {
  flex: none;
}

.over-modal {
  position: fixed;
  top: 4px;
  z-index: 60;
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  justify-content: flex-end;
  color: var(--text);
}
</style>
