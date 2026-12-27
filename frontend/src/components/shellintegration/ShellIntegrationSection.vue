<script setup lang="ts">
import { inject } from 'vue'
import { shellIntegrationServiceKey } from '../../services/shellintegration/shellIntegrationService'
import type { Host } from '../../types/hosts/host'
import ShellIntegrationToggle from './ShellIntegrationToggle.vue'

defineProps<{ host: Host }>()

// Optional, as in the other settings sections: an editor mounted by itself
// works without this one.
const service = inject(shellIntegrationServiceKey, null)
</script>

<template>
  <ShellIntegrationToggle v-if="service" :host="host" :service="service" />
</template>
