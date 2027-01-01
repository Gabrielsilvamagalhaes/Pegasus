<script setup lang="ts">
import { computed, useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSeenToEnd } from '../../composables/approval/useSeenToEnd'
import { requestText } from '../../services/approval/requestText'
import type { ApprovalRequest } from '../../types/approval/approval'

const props = defineProps<{ request: ApprovalRequest; shown: boolean }>()
/** Whether the end of the text was in view, at the size it has now. */
const emit = defineEmits<{ read: [isRead: boolean] }>()

defineSlots<{ plain?(props: { text: string }): unknown }>()

const { t } = useI18n()
const isEscaped = computed(() => props.request.parts.some((part) => part.escaped))
const text = computed(() => requestText(props.request))
const lines = computed(() => text.value.split('\n').length)
const characters = computed(() => [...text.value].length - (lines.value - 1))
const seen = useSeenToEnd(useTemplateRef<HTMLElement>('box'), () => props.shown)
watch(seen, (isRead) => emit('read', isRead))
</script>

<template>
  <!-- biome-ignore format: a line end between the parts would be part of the command -->
  <pre ref="box"><template v-for="(part, index) in request.parts" :key="index"><mark v-if="part.escaped">{{ part.text }}</mark><span v-else><slot name="plain" :text="part.text">{{ part.text }}</slot></span></template></pre>
  <p class="size">{{ t('approval.size', { characters, lines }, lines) }}</p>
  <p v-if="!seen" class="unread">{{ t('approval.unread') }}</p>
  <p v-if="isEscaped" class="hidden-characters">{{ t('approval.escaped') }}</p>
</template>

<style scoped>
/*
 * Every space and line end shows, nothing is cut off, and letters written from
 * right to left cannot change the order the rest is read in.
 */
pre {
  flex: 0 1 auto;
  min-height: 3em;
  max-height: 40vh;
  margin: 0;
  padding: 11px 14px;
  overflow: auto;
  border: 1px solid var(--agent);
  border-radius: 10px;
  background: var(--surface);
  direction: ltr;
  font: 600 16px / 1.5 var(--font-terminal);
  overflow-wrap: anywhere;
  unicode-bidi: bidi-override;
  user-select: text;
  white-space: pre-wrap;
}

mark {
  border-radius: 3px;
  background: var(--danger);
  color: var(--solid-surface, var(--surface));
}

p {
  flex: none;
  color: var(--text-muted);
  font-size: 12px;
}

.unread {
  color: var(--text);
  font-weight: 600;
}
</style>
