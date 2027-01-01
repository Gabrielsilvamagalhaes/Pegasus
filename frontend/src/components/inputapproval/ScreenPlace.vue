<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ScreenToApprove } from '../../types/inputapproval/screenToApprove'

/** Where on its screen the program is: the line it marks, or else its cursor. */
const props = defineProps<{ screen: ScreenToApprove; hasJustMoved: boolean }>()

const { t } = useI18n()
const isMarked = computed(() => props.screen.marked.length > 0)
const place = computed(() => {
  if (isMarked.value) return 'marked'
  return props.screen.cursorRow > 0 ? 'cursor' : 'nowhere'
})
const note = computed(() =>
  t(
    `inputapproval.whole.${props.hasJustMoved ? 'moved' : 'counts'}.${place.value}`,
    Math.max(props.screen.marked.length, 1),
  ),
)
</script>

<template>
  <div class="place">
    <p v-if="screen.cursorRow > 0" data-field="cursor">
      {{ t('inputapproval.whole.cursor', { row: screen.cursorRow, column: screen.cursorColumn }) }}
      <code>{{ screen.cursorText.trim() }}</code>
    </p>
    <p v-if="isMarked" data-field="marked">
      {{ t('inputapproval.whole.marked', screen.marked.length) }}
      <code v-for="(text, index) in screen.marked" :key="index">{{ text }}</code>
    </p>
    <p
      v-if="screen.isLive"
      data-field="counts"
      :class="{ warning: hasJustMoved }"
      :role="hasJustMoved ? 'alert' : undefined"
    >
      {{ note }}
    </p>
  </div>
</template>

<style scoped>
.place {
  display: grid;
  flex: none;
  gap: 2px;
}

code {
  direction: ltr;
  font: 600 12.5px var(--font-terminal);
  overflow-wrap: anywhere;
  unicode-bidi: bidi-override;
  user-select: text;
}

code + code::before {
  content: " · ";
  white-space: pre;
}

.warning {
  color: var(--danger);
}
</style>
