<script setup lang="ts">
import { computed, inject } from 'vue'
import { editorKitKey } from '../../services/files/editorKit'
import { filesServiceKey } from '../../services/files/filesService'
import { useOpenFilesStore } from '../../stores/files/useOpenFilesStore'
import type { SessionTab } from '../../types/tabs/tab'
import EditorPanel from './EditorPanel.vue'

/** The place of the editor above the terminal of a tab, which is there with a file alone. */
const props = defineProps<{ tab: SessionTab; active: boolean }>()

// Optional: a window built without the services opens no file and still works.
const service = inject(filesServiceKey, null)
const loadKit = inject(editorKitKey, null)
const store = useOpenFilesStore()
const files = computed(() => store.filesOf(props.tab.tabId))
</script>

<template>
  <EditorPanel
    v-if="files.length && service && loadKit"
    :tab="tab"
    :active="active"
    :files="files"
    :service="service"
    :load-kit="loadKit"
  />
</template>
