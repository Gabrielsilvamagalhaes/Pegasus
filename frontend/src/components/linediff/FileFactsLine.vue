<script setup lang="ts">
import { computed } from 'vue'
import { shownText } from '../../services/files/shownText'
import type { FileRowFacts } from '../../types/linediff/fileRow'
import ChangeCount from './ChangeCount.vue'

/** The name of a file, and at the end of the line what is told of it. */
const props = defineProps<{ facts: FileRowFacts }>()

const name = computed(() => shownText(props.facts.name))
</script>

<template>
  <span class="name">{{ name }}</span>
  <span class="facts">
    <span v-if="facts.note" class="note" :class="{ warning: facts.isWarning }">
      {{ facts.note }}
    </span>
    <ChangeCount
      v-if="facts.hasLines"
      :added="facts.added ?? 0"
      :removed="facts.removed ?? 0"
    />
    <span>{{ facts.detail }}</span>
  </span>
</template>

<style scoped>
.name {
  flex: 1 1 auto;
  min-width: 0;
  font: 13px / 1.5 var(--font-terminal);
  overflow-wrap: anywhere;
}

.facts {
  display: flex;
  flex: 0 1 auto;
  flex-wrap: wrap;
  gap: 2px 12px;
  justify-content: flex-end;
  color: var(--text-muted);
  font-size: 12px;
}

.warning {
  color: var(--danger);
  font-weight: 600;
}

/* The name gets the whole width, and what is told of the file goes under it. */
@media (max-width: 760px) {
  .name {
    flex: 1 1 calc(100% - 22px);
  }

  .facts {
    justify-content: flex-start;
    padding-left: 22px;
  }
}
</style>
