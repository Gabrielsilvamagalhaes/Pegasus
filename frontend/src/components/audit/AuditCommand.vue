<script setup lang="ts">
import type { ApprovalPart } from '../../types/approval/approval'

/** What an agent sent. `line` cuts it to one line, beside a way to see all of it. */
defineProps<{ parts: ApprovalPart[]; line?: boolean }>()
</script>

<template>
  <!-- biome-ignore format: a line end between the parts would be part of the command -->
  <component :is="line ? 'code' : 'pre'"><template v-for="(part, index) in parts" :key="index"><mark v-if="part.escaped">{{ part.text }}</mark><span v-else>{{ part.text }}</span></template></component>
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
  overflow-wrap: anywhere;
  user-select: text;
  white-space: pre-wrap;
}

pre,
code {
  direction: ltr;
  font: 400 12px / 1.5 var(--font-terminal);
  unicode-bidi: bidi-override;
}

code {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

mark {
  border-radius: 3px;
  background: var(--danger);
  color: var(--solid-surface, var(--surface));
}
</style>
