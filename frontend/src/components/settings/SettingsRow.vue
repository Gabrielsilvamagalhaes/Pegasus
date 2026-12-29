<script setup lang="ts">
import { inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { claudeCodeServiceKey } from '../../services/claudecode/claudeCodeService'
import { useSettingsStore } from '../../stores/settings/useSettingsStore'
import ClaudeCodeMark from '../claudecode/ClaudeCodeMark.vue'
import WindowIcon from '../icons/WindowIcon.vue'

const { t } = useI18n()
const settings = useSettingsStore()
// Optional: a window built without the service has no agent to tell of.
const claudeCode = inject(claudeCodeServiceKey, null)
</script>

<template>
  <button
    type="button"
    class="quiet"
    name="open-settings"
    :aria-expanded="settings.isOpen"
    @click="settings.open()"
  >
    <WindowIcon name="gear" :size="18" />
    <span class="name">{{ t('settings.title') }}</span>
    <ClaudeCodeMark v-if="claudeCode" :service="claudeCode" />
  </button>
</template>

<style scoped>
button {
  gap: 12px;
  justify-content: flex-start;
  min-height: 34px;
  padding: 0 12px;
  font-weight: 400;
}

button[aria-expanded="true"] {
  background: var(--surface-selected);
}

.name {
  flex: 1;
  text-align: left;
}
</style>
