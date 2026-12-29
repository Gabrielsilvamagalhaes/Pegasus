<script setup lang="ts">
import type { IconName } from '../icons/iconShapes'
import WindowIcon from '../icons/WindowIcon.vue'

/** An icon that does something to a container or a project. */
defineProps<{ name: string; icon: IconName; label: string }>()
</script>

<template>
  <button type="button" class="icon" :name="name" :aria-label="label" :title="label">
    <WindowIcon :name="icon" />
  </button>
</template>

<style scoped>
button {
  width: 28px;
  min-height: 28px;
}
</style>
