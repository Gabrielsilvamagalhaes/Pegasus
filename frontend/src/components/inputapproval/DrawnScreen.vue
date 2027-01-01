<script setup lang="ts">
import { computed, type StyleValue, useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSeenToEnd } from '../../composables/approval/useSeenToEnd'
import { spanLookOf } from '../../services/inputapproval/spanLook'
import { useThemeStore } from '../../stores/themes/useThemeStore'
import type { ScreenSpan, ScreenToApprove } from '../../types/inputapproval/screenToApprove'

/** The screen of a program with its colors and its cursor, in a box that scrolls. */
const props = defineProps<{ screen: ScreenToApprove; shown: boolean }>()
/** Whether the last row of it was in view. */
const emit = defineEmits<{ read: [isRead: boolean] }>()

const { t } = useI18n()
const themes = useThemeStore()
const seen = useSeenToEnd(useTemplateRef<HTMLElement>('box'), () => props.shown)
watch(seen, (isRead) => emit('read', isRead))

function styleOf(span: ScreenSpan): StyleValue {
  const { ink, ground } = spanLookOf(span, themes.shown)
  return {
    color: ink,
    background: ground ?? undefined,
    fontWeight: span.isBold ? 600 : undefined,
    fontStyle: span.isItalic ? 'italic' : undefined,
    textDecoration: span.isUnderlined ? 'underline' : undefined,
  }
}
const rows = computed(() =>
  props.screen.rows.map((row) => row.map((span) => ({ ...span, style: styleOf(span) }))),
)
</script>

<template>
  <!-- biome-ignore lint/a11y/noNoninteractiveTabindex: without it the keyboard cannot scroll the screen -->
  <section ref="box" class="screen" tabindex="0" :aria-label="t('inputapproval.whole.label')">
    <!-- Always as wide as the terminal: a bar that came and went would count as unread. -->
    <div class="rows" :style="{ minWidth: `${screen.columns}ch` }">
      <!-- biome-ignore format: a line end between the stretches would be a blank on the screen -->
      <div v-for="(row, index) in rows" :key="index" class="row"><span v-for="(span, place) in row" :key="place" :style="span.style" :data-cursor="span.isCursor || undefined">{{ span.text }}</span></div>
    </div>
  </section>
  <p v-if="!seen" class="unread">{{ t('approval.unread') }}</p>
</template>

<style scoped>
/* Solid in Liquid Glass too: the colors of the program are made readable on it. */
.screen {
  flex: 0 1 auto;
  min-height: 120px;
  padding: 6px 10px;
  overflow: auto;
  border: 1px solid var(--agent);
  border-radius: 10px;
  background: var(--solid-surface, var(--surface));
}

/* As in ApprovalText.vue: nothing is read in another order than it has. */
.rows {
  width: max-content;
  direction: ltr;
  font: 400 11.5px / 15px var(--font-terminal);
  unicode-bidi: bidi-override;
  user-select: text;
  white-space: pre;
}

.row {
  min-height: 15px;
}

.unread {
  flex: none;
  font-size: 12px;
  font-weight: 600;
}

@media (max-width: 760px) {
  .rows {
    font-size: 10.5px;
    line-height: 14px;
  }

  .row {
    min-height: 14px;
  }
}
</style>
