<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import WindowIcon from '../icons/WindowIcon.vue'

/**
 * Covers the chat while files are dragged over it. ChatFrame.vue is what they are dropped
 * on: Wails gives it a class meanwhile, and tells the backend where the files are.
 */
const { t } = useI18n()
</script>

<template>
  <div class="drop-area" aria-hidden="true">
    <div class="edge" />
    <WindowIcon name="clip" :size="28" class="sign" />
    <strong>{{ t('attachments.drop.title') }}</strong>
    <span class="note">{{ t('attachments.drop.note') }}</span>
  </div>
</template>

<style scoped>
.drop-area {
  position: absolute;
  z-index: 9;
  inset: 0;
  display: none;
  gap: 4px;
  place-content: center;
  justify-items: center;
  padding: 24px;
  border-radius: 9px;
  /* In Liquid Glass --surface lets everything through. */
  background: color-mix(in srgb, var(--solid-surface, var(--surface)) 93%, transparent);
  text-align: center;
  pointer-events: none;
}

:global(.file-drop-target-active .drop-area) {
  display: grid;
}

.edge {
  position: absolute;
  inset: 10px;
  border: 2px dashed var(--you);
  border-radius: 10px;
}

.sign {
  margin-bottom: 6px;
  color: var(--you);
}

strong {
  font: 600 15px / 1.35 var(--font-ui);
}

.note {
  max-width: 220px;
  color: var(--text-muted);
}
</style>
