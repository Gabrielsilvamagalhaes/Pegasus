<script setup lang="ts">
import WindowIcon from '../icons/WindowIcon.vue'

/**
 * The top of a panel beside the terminal, with its mark in the slot. `detail` is a line under
 * the title: a version, or what is wrong. `name` tells its buttons from those of other panels.
 */
defineProps<{
  title: string
  detail: string
  name: string
  refreshLabel: string
  closeLabel: string
  reading?: boolean
  refreshable?: boolean
}>()
const emit = defineEmits<{ refresh: []; close: [] }>()
defineSlots<{ default(): unknown }>()
</script>

<template>
  <div class="heading">
    <slot />
    <div class="words">
      <h2 :title="title">{{ title }}</h2>
      <span :title="detail">{{ detail }}</span>
    </div>
    <button
      v-if="refreshable"
      type="button"
      class="icon"
      :name="`refresh-${name}`"
      :aria-label="refreshLabel"
      :title="refreshLabel"
      :aria-busy="reading"
      @click="emit('refresh')"
    >
      <WindowIcon name="refresh" />
    </button>
    <button
      type="button"
      class="icon"
      :name="`close-${name}`"
      :aria-label="closeLabel"
      :title="closeLabel"
      @click="emit('close')"
    >
      <WindowIcon name="close" />
    </button>
  </div>
</template>

<style scoped>
.heading {
  display: flex;
  flex: none;
  gap: 10px;
  align-items: center;
  min-height: 50px;
  padding: 0 6px 0 14px;
}

.words {
  display: grid;
  flex: 1;
  min-width: 0;
}

h2 {
  font-size: 13px;
}

h2,
span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

span {
  color: var(--text-muted);
  font-size: 12px;
}

button {
  width: 30px;
  min-height: 30px;
}

[aria-busy="true"] svg {
  animation: turn 1s linear infinite;
}

@keyframes turn {
  to {
    transform: rotate(1turn);
  }
}

@media (prefers-reduced-motion: reduce) {
  [aria-busy="true"] svg {
    animation: none;
    opacity: 0.5;
  }
}
</style>
