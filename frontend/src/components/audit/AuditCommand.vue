<script setup lang="ts">
import type { ApprovalPart } from '../../types/approval/approval'

defineProps<{ parts: ApprovalPart[] }>()
</script>

<template>
  <!-- biome-ignore format: a line end between the parts would be part of the command -->
  <pre><template v-for="(part, index) in parts" :key="index"><mark v-if="part.escaped">{{ part.text }}</mark><span v-else>{{ part.text }}</span></template></pre>
</template>

<style scoped>
/* As in ApprovalText.vue: nothing is hidden, cut off or read in another order. */
pre {
  max-height: 10em;
  margin: 0;
  padding: 8px;
  overflow: auto;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--surface);
  direction: ltr;
  font-family: var(--font-terminal);
  overflow-wrap: anywhere;
  unicode-bidi: bidi-override;
  user-select: text;
  white-space: pre-wrap;
}

mark {
  border-radius: 3px;
  background: var(--danger);
  color: var(--surface);
}
</style>
