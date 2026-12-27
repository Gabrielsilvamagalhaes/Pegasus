<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useTerminalFontSize } from '../../composables/terminal/useTerminalFontSize'
import { injectRequired } from '../../services/injectRequired'
import { fontSizeStorageKey } from '../../services/terminal/fontSizeStorage'
import type { SessionTab } from '../../types/tabs/tab'

defineProps<{ tab: SessionTab }>()
const emit = defineEmits<{ disconnect: []; closeTab: [] }>()

const { t } = useI18n()
const fontSize = useTerminalFontSize(injectRequired(fontSizeStorageKey))
</script>

<template>
  <div class="bar">
    <span class="target" :title="t('terminal.session.clipboardHint')">
      {{ t('terminal.session.target', { ...tab }) }}
    </span>
    <button
      type="button"
      name="font-smaller"
      :aria-label="t('terminal.session.fontSmaller')"
      @click="fontSize.apply('fontSmaller')"
    >
      {{ t('terminal.session.fontSmallerSymbol') }}
    </button>
    <button
      type="button"
      name="font-larger"
      :aria-label="t('terminal.session.fontLarger')"
      @click="fontSize.apply('fontLarger')"
    >
      {{ t('terminal.session.fontLargerSymbol') }}
    </button>
    <template v-if="tab.endReason">
      <span role="status">{{ t(`terminal.ended.${tab.endReason}`) }}</span>
      <button type="button" name="close-session-tab" @click="emit('closeTab')">
        {{ t('terminal.session.closeTab') }}
      </button>
    </template>
    <button v-else type="button" name="disconnect" @click="emit('disconnect')">
      {{ t('terminal.session.disconnect') }}
    </button>
  </div>
</template>

<style scoped>
.bar {
  display: flex;
  gap: 12px;
  align-items: center;
  padding: 6px 10px;
  border-bottom: 1px solid var(--border);
  background: var(--surface-raised);
}

.target {
  flex: 1;
  overflow: hidden;
  font-family: var(--font-terminal);
  text-overflow: ellipsis;
  white-space: nowrap;
}

button {
  padding: 4px 10px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: transparent;
}
</style>
