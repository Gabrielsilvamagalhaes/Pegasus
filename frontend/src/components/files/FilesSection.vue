<script setup lang="ts">
import { computed, inject } from 'vue'
import { useOpenFilesUpkeep } from '../../composables/files/useOpenFilesUpkeep'
import { editorKitKey } from '../../services/files/editorKit'
import { filesServiceKey } from '../../services/files/filesService'
import { windowCloseServiceKey } from '../../services/tabs/windowCloseService'
import { useReconnectStore } from '../../stores/reconnect/useReconnectStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import { useSidebarStore } from '../../stores/window/useSidebarStore'
import FilesPanel from './FilesPanel.vue'
import FilesPlace from './FilesPlace.vue'

/** The view of the sidebar with the files of the tab in front. */

// Optional: a window built without the services shows no files and still works.
const service = inject(filesServiceKey, null)
const loadKit = inject(editorKitKey, null)
const closing = inject(windowCloseServiceKey, null)
if (service && closing) useOpenFilesUpkeep(service, closing)

const tabs = useTabStore()
const sidebar = useSidebarStore()
const reconnects = useReconnectStore()
const tab = computed(() => tabs.activeTab)
const place = computed(() => {
  if (!tab.value) return 'none'
  if (!tab.value.endReason) return null
  if (tab.value.waiting) return 'waiting'
  return reconnects.attempts.get(tab.value.tabId)?.connecting ? 'connecting' : 'ended'
})
</script>

<template>
  <!-- Built when it is looked at: until then no server is asked for its files. -->
  <template v-if="service && loadKit && sidebar.view === 'files'">
    <FilesPlace
      v-if="place"
      :place="place"
      :host="tab?.label || tab?.address || ''"
      @show-sessions="sidebar.view = 'sessions'"
    />
    <FilesPanel
      v-else-if="tab"
      :key="tab.sessionId"
      :tab="tab"
      :service="service"
      :load-kit="loadKit"
    />
  </template>
</template>
