<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useLastTabs } from '../../composables/lasttabs/useLastTabs'
import { credentialServiceKey } from '../../services/credentials/credentialService'
import { hostServiceKey } from '../../services/hosts/hostService'
import { injectRequired } from '../../services/injectRequired'
import { lastTabsStorageKey } from '../../services/lasttabs/lastTabsStorage'
import { terminalServiceKey } from '../../services/terminal/terminalService'
import { useLastTabsStore } from '../../stores/lasttabs/useLastTabsStore'
import { useSettingsStore } from '../../stores/settings/useSettingsStore'
import WindowIcon from '../icons/WindowIcon.vue'

/** Brings the tabs back, as it is always mounted, and says so the first time. */

const { t } = useI18n()
const store = useLastTabsStore()
const settings = useSettingsStore()
useLastTabs({
  storage: injectRequired(lastTabsStorageKey),
  terminal: injectRequired(terminalServiceKey),
  credentials: injectRequired(credentialServiceKey),
  hosts: injectRequired(hostServiceKey),
})

function onChangeClick(): void {
  store.isExplaining = false
  settings.open('preferences')
}
</script>

<template>
  <div v-if="store.isExplaining" class="note" role="status">
    <span>{{ t('lasttabs.explain.text') }}</span>
    <button type="button" class="quiet small change" name="change-last-tabs" @click="onChangeClick">
      {{ t('lasttabs.explain.change') }}
    </button>
    <button
      type="button"
      class="icon"
      name="dismiss-last-tabs"
      :aria-label="t('lasttabs.explain.dismiss')"
      :title="t('lasttabs.explain.dismiss')"
      @click="store.isExplaining = false"
    >
      <WindowIcon name="close" :size="14" />
    </button>
  </div>
</template>

<style scoped>
.note {
  display: flex;
  flex-wrap: wrap;
  gap: 6px 12px;
  align-items: center;
  padding: 7px 8px 7px 14px;
  border-bottom: 1px solid var(--border);
  background: var(--surface-raised);
}

span {
  flex: 1 1 260px;
}

.change {
  color: var(--you);
}

.icon {
  width: 28px;
  min-height: 28px;
}
</style>
