<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { injectRequired } from '../../services/injectRequired'
import { terminalServiceKey } from '../../services/terminal/terminalService'
import { useOpenFilesStore } from '../../stores/files/useOpenFilesStore'
import { useTabClosingStore } from '../../stores/files/useTabClosingStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import WindowDialog from '../window/WindowDialog.vue'
import NameList from './NameList.vue'

/** Asks before a tab whose files are not all saved is closed. */
const { t } = useI18n()
const service = injectRequired(terminalServiceKey)
const tabs = useTabStore()
const files = useOpenFilesStore()
const closing = useTabClosingStore()

const tab = computed(() => tabs.tabs.find(({ tabId }) => tabId === closing.asked) ?? null)
const paths = computed(() =>
  tab.value ? files.unsavedIn(tab.value.tabId).map((file) => file.path) : [],
)
const isOpen = computed({
  get: () => tab.value !== null,
  set: (open) => {
    if (!open) closing.asked = null
  },
})

function onDiscard(): void {
  const closed = tab.value
  closing.asked = null
  if (closed) void tabs.close(service, closed.tabId)
}
</script>

<template>
  <WindowDialog
    v-model:open="isOpen"
    :title="t('files.unsaved.tabTitle', { host: tab?.label || tab?.address || '' })"
  >
    <p>{{ t('files.unsaved.tabText', paths.length) }}</p>
    <NameList :names="paths" />
    <div class="actions">
      <button type="button" name="keep-tab" @click="isOpen = false">
        {{ t('files.unsaved.keep') }}
      </button>
      <button type="button" class="danger" name="discard-tab" @click="onDiscard">
        {{ t('files.unsaved.discard') }}
      </button>
    </div>
  </WindowDialog>
</template>

<style scoped>
.actions {
  display: flex;
  gap: 10px;
  justify-content: flex-end;
}
</style>
