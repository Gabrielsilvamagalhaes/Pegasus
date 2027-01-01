<script setup lang="ts">
/** How much of something is in use: words, and a bar from 0 to 1 that says the same. */
defineProps<{ label: string; text: string; share: number; detail?: string; alarming?: boolean }>()
</script>

<template>
  <div class="meter" :class="{ alarming }" :title="detail">
    <span class="words">
      <span class="label">{{ label }}</span>
      <span class="text">{{ text }}</span>
    </span>
    <span class="track" aria-hidden="true">
      <span class="filled" :style="{ width: `${share * 100}%` }"></span>
    </span>
  </div>
</template>

<style scoped>
/* Not .bar for the filled part: glass.css takes the background off every .bar. */
.meter {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 4px;
}

.words {
  display: flex;
  gap: 6px;
  justify-content: space-between;
  font-size: 12px;
  line-height: 1.3;
}

.label {
  color: var(--text-muted);
}

.text {
  overflow: hidden;
  font-variant-numeric: tabular-nums;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.track,
.filled {
  display: block;
  height: 4px;
  border-radius: 2px;
}

.track {
  overflow: hidden;
  background: var(--surface-selected);
}

.filled {
  background: var(--you);
}

.alarming .text {
  color: var(--danger);
}

.alarming .filled {
  background: var(--danger);
}
</style>
