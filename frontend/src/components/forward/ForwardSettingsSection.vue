<script setup lang="ts">
import { inject } from 'vue'
import { forwardServiceKey } from '../../services/forward/forwardService'
import type { Host } from '../../types/hosts/host'
import HostForwardSettings from './HostForwardSettings.vue'

defineProps<{ host: Host }>()

/**
 * The entry of `hostSettingsSections`. A window composed without the forward
 * service, as the tests of the host list are, shows no section instead of
 * breaking the whole editor. provideServices.ts always provides it.
 */
const available = inject(forwardServiceKey, null) !== null
if (!available) console.info(JSON.stringify({ event: 'forward_service_missing' }))
</script>

<template>
  <HostForwardSettings v-if="available" :host="host" />
</template>
