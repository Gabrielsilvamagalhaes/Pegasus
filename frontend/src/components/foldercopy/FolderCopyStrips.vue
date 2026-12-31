<script setup lang="ts">
import { useSessionFolderCopies } from '../../composables/foldercopy/useSessionFolderCopies'
import type { FolderCopyService } from '../../services/foldercopy/folderCopyService'
import { useViewTabStore } from '../../stores/tabs/useViewTabStore'
import type { TerminalSessionId } from '../../types/terminal/terminal'
import FolderCopyStrip from './FolderCopyStrip.vue'

/** The folders that an agent copies through a session, at the end of its terminal. */
const props = defineProps<{ service: FolderCopyService; sessionId: TerminalSessionId }>()

const views = useViewTabStore()
const copies = useSessionFolderCopies(props.service, () => props.sessionId)
</script>

<template>
  <div v-if="copies.length" class="folder-copies">
    <FolderCopyStrip
      v-for="copy in copies"
      :key="copy.id"
      :copy="copy"
      @stop="service.stop(copy.id)"
      @close="service.close(copy.id)"
      @changes="views.open({ kind: 'agentchanges' })"
    />
  </div>
</template>

<style scoped>
.folder-copies {
  position: absolute;
  right: 0;
  bottom: 0;
  left: 0;
  max-height: 100%;
  overflow-y: auto;
}
</style>
