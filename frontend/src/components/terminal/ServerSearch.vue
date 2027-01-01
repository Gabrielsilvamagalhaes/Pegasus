<script setup lang="ts">
import { useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import WindowIcon from '../icons/WindowIcon.vue'

/** The field that finds a card, or takes the address of another server. */
defineProps<{
  /** What Enter does, empty while it does nothing. */
  hint: string
  /** The host that Enter connects to, empty for none. */
  current: string
}>()
const emit = defineEmits<{ keydown: [event: KeyboardEvent] }>()
const typed = defineModel<string>({ required: true })

const { t } = useI18n()
const field = useTemplateRef<HTMLInputElement>('field')
// It never takes the focus by itself: it can appear while the user types elsewhere.
defineExpose({ focus: () => field.value?.focus() })
</script>

<template>
  <div class="server-search">
    <div class="field">
      <WindowIcon name="search" :size="17" />
      <input
        ref="field"
        v-model="typed"
        name="server"
        autocomplete="off"
        spellcheck="false"
        :aria-label="t('terminal.form.search')"
        :placeholder="t('terminal.form.search')"
        @keydown="emit('keydown', $event)"
      />
    </div>
    <p v-if="hint" class="keys">
      <span v-if="current"><kbd>{{ t('hostcards.arrows') }}</kbd> {{ t('picker.toMove') }}</span>
      <span><kbd>{{ t('picker.enter') }}</kbd> {{ hint }}</span>
      <!-- The focus stays in the field, so the chosen card is said here. -->
      <span v-if="current" class="unseen" role="status">
        {{ t('hostcards.current', { name: current }) }}
      </span>
    </p>
  </div>
</template>

<style scoped>
.server-search {
  display: grid;
  gap: 8px;
}

.field {
  display: flex;
  gap: 14px;
  align-items: center;
  height: 48px;
  padding: 0 16px;
  border: 1px solid var(--field-border);
  border-radius: 12px;
  background: color-mix(in srgb, var(--surface-raised) 65%, var(--surface));
  color: var(--text-muted);
}

/* The frame around it all shows the focus. */
.field:focus-within {
  border-color: var(--you);
  outline: 1px solid var(--you);
}

input {
  flex: 1;
  height: 100%;
  padding: 0;
  border: 0;
  outline: none;
  background: transparent;
  font: 400 15px / 1.4 var(--font-terminal);
}

.keys {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 18px;
  padding: 0 4px;
  color: var(--text-muted);
  font-size: 12px;
}

kbd {
  color: var(--text);
  font: 400 12px / 1.4 var(--font-terminal);
}

.unseen {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip-path: inset(50%);
}

@media (max-width: 760px), (max-height: 460px) {
  .keys {
    display: none;
  }
}
</style>
