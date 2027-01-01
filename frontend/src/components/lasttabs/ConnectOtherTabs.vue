<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useWaitingState } from '../../composables/lasttabs/useWaitingState'
import { useWaitingTabConnection } from '../../composables/lasttabs/useWaitingTabConnection'
import { credentialServiceKey } from '../../services/credentials/credentialService'
import { injectRequired } from '../../services/injectRequired'
import { terminalServiceKey } from '../../services/terminal/terminalService'
import { useSplitStore } from '../../stores/tabs/useSplitStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import WindowIcon from '../icons/WindowIcon.vue'

/** Under the list of tabs: connects those of the last time that nobody went to yet. */

const { t } = useI18n()
const tabs = useTabStore()
const split = useSplitStore()
const stateOf = useWaitingState()
const connect = useWaitingTabConnection(
  injectRequired(terminalServiceKey),
  injectRequired(credentialServiceKey),
)
const others = computed(() =>
  tabs.tabs.filter(
    ({ tabId, waiting }) => waiting && stateOf(tabId) === 'idle' && !split.isVisible(tabId),
  ),
)

function onConnectOthersClick(): void {
  for (const { tabId } of others.value) void connect(tabId)
}
</script>

<template>
  <button
    v-if="others.length"
    type="button"
    class="quiet"
    name="connect-other-tabs"
    @click="onConnectOthersClick"
  >
    <WindowIcon name="plug" :size="18" />
    {{ t('lasttabs.connectOthers', others.length) }}
  </button>
</template>

<style scoped>
button {
  display: flex;
  gap: 12px;
  align-items: center;
  min-height: 34px;
  padding: 0 12px;
  justify-content: flex-start;
  text-align: left;
}
</style>
