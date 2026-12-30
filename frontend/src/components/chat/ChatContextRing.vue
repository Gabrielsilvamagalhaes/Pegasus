<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { contextLevel, contextPercent, shortTokens } from '../../composables/chat/contextUse'
import type { ChatContextUse } from '../../types/chat/chat'
import GlassPlate from '../glass/GlassPlate.vue'

/** A ring that fills as the context of the chat does, with the numbers in a popover. */
const props = defineProps<{ use: ChatContextUse }>()

const { t } = useI18n()
const isShown = ref(false)
const percent = computed(() => contextPercent(props.use))
const used = computed(() => shortTokens(props.use.used))
const total = computed(() => shortTokens(props.use.window))
const label = computed(() =>
  t('chat.context', { percent: percent.value, used: used.value, window: total.value }),
)
</script>

<template>
  <div class="context">
    <button
      type="button"
      class="icon"
      name="chat-context"
      :class="contextLevel(percent)"
      :aria-label="label"
      @mouseenter="isShown = true"
      @mouseleave="isShown = false"
      @focus="isShown = true"
      @blur="isShown = false"
      @click="isShown = true"
      @keydown.esc="isShown = false"
    >
      <svg viewBox="0 0 18 18" width="18" height="18" aria-hidden="true">
        <circle cx="9" cy="9" r="7" />
        <circle class="used" cx="9" cy="9" r="7" pathLength="100" :stroke-dasharray="`${percent} 100`" />
      </svg>
    </button>
    <!-- The button says the same to a screen reader. -->
    <div v-if="isShown" class="numbers" data-field="context" data-glass="over" aria-hidden="true">
      <GlassPlate />
      <p><strong>{{ percent }}%</strong> {{ used }}/{{ total }}</p>
    </div>
  </div>
</template>

<style scoped>
.context {
  position: relative;
  flex: none;
}

.icon {
  width: 30px;
  min-height: 30px;
}

svg {
  fill: none;
  stroke: var(--border);
  stroke-width: 2.6;
  transform: rotate(-90deg);
}

.used {
  stroke: var(--you);
  transition: stroke-dasharray 0.3s;
}

.high .used {
  stroke: var(--agent);
}

.full .used {
  stroke: var(--danger);
}

/* It lets the pointer through to the field under it. */
.numbers {
  position: absolute;
  z-index: 2;
  bottom: calc(100% + 4px);
  left: 50%;
  padding: 3px 7px;
  border: 1px solid var(--border);
  border-radius: 7px;
  background: var(--surface);
  transform: translateX(-50%);
  pointer-events: none;
}

/* What is typed in the field must not show through the glass: WebKitGTK does not blur it here. */
.context .numbers :deep(.glass-frost) {
  background: var(--solid-surface);
}

p {
  color: var(--text-muted);
  font: 400 11px / 1.45 var(--font-ui);
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}

strong {
  margin-right: 3px;
  color: var(--text);
  font-weight: 600;
}

@media (prefers-reduced-motion: reduce) {
  .used {
    transition: none;
  }
}
</style>
