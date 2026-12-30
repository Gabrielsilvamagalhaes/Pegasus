<script setup lang="ts">
import { computed, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'

/** How much the model thinks before it answers. Empty is as Claude Code has it. */
const props = defineProps<{ efforts: readonly string[]; chosen: string }>()
const emit = defineEmits<{ choose: [effort: string] }>()

const { t, te } = useI18n()
const levels = useTemplateRef<HTMLElement>('levels')
/** A later Claude Code can have levels that this version has no words for. */
function wordsOf(effort: string, part: 'name' | 'note', other: string): string {
  const key = `chat.engine.efforts.${effort}.${part}`
  return te(key) ? t(key) : other
}
const note = computed(() =>
  props.chosen ? wordsOf(props.chosen, 'note', '') : t('chat.engine.effortDefault'),
)

function onDefaultClick(): void {
  // The button goes away, and the menu closes when it loses the focus.
  levels.value?.querySelector('button')?.focus()
  emit('choose', '')
}
</script>

<template>
  <section>
    <div class="head">
      <h3>{{ t('chat.engine.effort') }}</h3>
      <button
        v-if="chosen"
        type="button"
        class="quiet small"
        name="chat-effort-default"
        @click="onDefaultClick"
      >
        {{ t('chat.engine.useDefault') }}
      </button>
    </div>
    <fieldset ref="levels" class="efforts" data-glass-thumb :aria-label="t('chat.engine.effort')">
      <button
        v-for="effort in efforts"
        :key="effort"
        type="button"
        class="quiet"
        name="chat-effort"
        :aria-pressed="effort === chosen"
        @click="emit('choose', effort)"
      >
        {{ wordsOf(effort, 'name', effort) }}
      </button>
    </fieldset>
    <p>{{ note }}</p>
  </section>
</template>

<style scoped>
section {
  display: grid;
  gap: 6px;
  margin-top: 6px;
  padding: 8px 8px 4px;
  border-top: 1px solid var(--border);
}

.head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  min-height: 24px;
}

h3 {
  margin: 0;
  color: var(--text-muted);
  font: 600 12px / 1.4 var(--font-ui);
}

fieldset {
  display: flex;
  gap: 2px;
  padding: 2px;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--surface);
}

fieldset button {
  flex: 1 1 0;
  min-width: 0;
  min-height: 30px;
  padding: 0 2px;
  border-radius: 6px;
  color: var(--text-muted);
  font-size: 12px;
}

button[aria-pressed="true"] {
  background: var(--you);
  color: var(--text-on-color);
}

.head button {
  min-height: 24px;
  padding: 0 8px;
  color: var(--you);
  font-size: 12px;
}

/* Two lines, so that the menu keeps its height. */
p {
  min-height: 34px;
  color: var(--text-muted);
  font-size: 12px;
  line-height: 17px;
}
</style>
