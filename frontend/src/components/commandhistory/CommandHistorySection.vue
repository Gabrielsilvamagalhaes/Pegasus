<script setup lang="ts">
import { inject } from 'vue'
import { commandHistoryServiceKey } from '../../services/commandhistory/commandHistoryService'
import type { Host } from '../../types/hosts/host'
import SuggestedCommandsEditor from './SuggestedCommandsEditor.vue'

defineProps<{ host: Host }>()

// Optional, as in the other settings sections: an editor mounted by itself
// works without this one.
const service = inject(commandHistoryServiceKey, null)
</script>

<template>
  <SuggestedCommandsEditor v-if="service" :host="host" :service="service" />
</template>
