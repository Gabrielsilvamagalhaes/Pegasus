<script setup lang="ts">
import { inject } from 'vue'
import { hostKeyServiceKey } from '../../services/hostkey/hostKeyService'
import type { Host } from '../../types/hosts/host'
import StoredHostKey from './StoredHostKey.vue'

defineProps<{ host: Host }>()

// Optional here only: a host editor mounted by itself, as other features' tests
// do, has no host keys. HostKeyPrompt is in every window and requires it.
const service = inject(hostKeyServiceKey, null)
</script>

<template>
  <StoredHostKey v-if="service" :service="service" :address="host.address" :port="host.port" />
</template>
