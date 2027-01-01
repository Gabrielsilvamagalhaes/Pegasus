<script setup lang="ts">
import { inject } from 'vue'
import { dictationServiceKey } from '../../services/dictation/dictationService'
import { lastTabsStorageKey } from '../../services/lasttabs/lastTabsStorage'
import { autoReconnectStorageKey } from '../../services/reconnect/autoReconnectStorage'
import { trayServiceKey } from '../../services/tray/trayService'
import { updateServiceKey } from '../../services/update/updateService'
import DictationSettings from '../dictation/DictationSettings.vue'
import LastTabsChoice from '../lasttabs/LastTabsChoice.vue'
import AutoReconnectChoice from '../reconnect/AutoReconnectChoice.vue'
import TerminalPreferenceFields from '../terminal/TerminalPreferenceFields.vue'
import WindowClosingChoice from '../tray/WindowClosingChoice.vue'
import UpdatePreferences from '../update/UpdatePreferences.vue'
import NoticeSettings from './NoticeSettings.vue'

/** Everything here counts as soon as it is changed: there is nothing to save. */
// Optional: a window built without a service leaves its part out.
const autoReconnect = inject(autoReconnectStorageKey, null)
const lastTabs = inject(lastTabsStorageKey, null)
const tray = inject(trayServiceKey, null)
const updates = inject(updateServiceKey, null)
const dictation = inject(dictationServiceKey, null)
</script>

<template>
  <div class="preferences">
    <AutoReconnectChoice v-if="autoReconnect" :storage="autoReconnect" />
    <LastTabsChoice v-if="lastTabs" :storage="lastTabs" />
    <WindowClosingChoice v-if="tray" :service="tray" />
    <DictationSettings v-if="dictation" :service="dictation" />
    <TerminalPreferenceFields />
    <NoticeSettings />
    <UpdatePreferences v-if="updates" :service="updates" />
  </div>
</template>

<style scoped>
.preferences {
  display: grid;
  gap: 20px;
}

.preferences > :deep(section) {
  display: grid;
  gap: 14px;
}

.preferences > :deep(section + section) {
  padding-top: 20px;
  border-top: 1px solid var(--border);
}
</style>
