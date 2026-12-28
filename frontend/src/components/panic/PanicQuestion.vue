<script setup lang="ts">
import { useStrayInputGuard } from '../../composables/hostkey/useStrayInputGuard'

defineProps<{ question: string; accept: string; refuse: string }>()
const emit = defineEmits<{ accept: []; refuse: [] }>()

// The second click of a double click on what was here must answer nothing.
const ready = useStrayInputGuard()

function onAcceptClick(): void {
  if (ready.value) emit('accept')
}

function onRefuseClick(): void {
  if (ready.value) emit('refuse')
}
</script>

<template>
  <!-- The confirming button comes first: the safe one ends up under the pointer. -->
  <fieldset class="question" :class="{ settling: !ready }" :aria-label="question">
    <!-- mousedown.prevent: the focus stays in the terminal or the field it is in. -->
    <button type="button" name="panic-accept" @mousedown.prevent @click="onAcceptClick">
      {{ accept }}
    </button>
    <span>{{ question }}</span>
    <button type="button" name="panic-refuse" @mousedown.prevent @click="onRefuseClick">
      {{ refuse }}
    </button>
  </fieldset>
</template>

<style scoped>
/* A grid that never wraps: the two buttons stay at opposite ends. */
.question {
  display: grid;
  grid-template-columns: auto 1fr auto;
  gap: 16px;
  align-items: center;
  width: 100%;
}

span {
  text-align: center;
}

/* The width of narrowWindow in useSidebarStore.ts. */
@media (max-width: 760px) {
  .question {
    grid-template-columns: 1fr auto;
    gap: 8px;
    justify-items: start;
  }

  span {
    grid-column: 1 / -1;
    grid-row: 1;
    text-align: left;
  }
}

.settling button {
  opacity: 0.6;
  cursor: default;
}
</style>
