<script setup lang="ts">
import { inject } from 'vue'
import {
  type FolderCopyService,
  folderCopyServiceKey,
} from '../../services/foldercopy/folderCopyService'
import type { SessionTab } from '../../types/tabs/tab'
import FolderCopyStrips from './FolderCopyStrips.vue'

defineProps<{ tab: SessionTab }>()

// Optional: a window built without the service shows no strip and still works.
const service: FolderCopyService | null = inject(folderCopyServiceKey, null)
</script>

<template>
  <FolderCopyStrips v-if="service" :service="service" :session-id="tab.sessionId" />
</template>
