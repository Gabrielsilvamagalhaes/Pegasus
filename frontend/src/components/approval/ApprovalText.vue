<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ApprovalPart } from '../../types/approval/approval'

const props = defineProps<{ parts: ApprovalPart[] }>()

const { t } = useI18n()
const isEscaped = computed(() => props.parts.some((part) => part.escaped))
const lineCount = computed(
  () => props.parts.reduce((text, part) => text + part.text, '').split('\n').length,
)
</script>

<template>
  <!-- biome-ignore format: a line end between the parts would be part of the command -->
  <pre><template v-for="(part, index) in parts" :key="index"><mark v-if="part.escaped">{{ part.text }}</mark><span v-else>{{ part.text }}</span></template></pre>
  <p v-if="lineCount > 1">{{ t('approval.lines', { count: lineCount }) }}</p>
  <p v-if="isEscaped">{{ t('approval.escaped') }}</p>
</template>

<style scoped>
/*
 * Every space and line end shows, nothing is cut off, and letters written from
 * right to left cannot change the order the rest is read in.
 */
pre {
  max-height: 40vh;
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

p {
  margin: 0;
  color: var(--text-muted);
}
</style>
