<script setup lang="ts">
import { inject } from 'vue'
import { policyServiceKey } from '../../services/policy/policyService'
import type { Host } from '../../types/hosts/host'
import PolicySettings from './PolicySettings.vue'

defineProps<{ host: Host }>()

// Optional, as in the other settings sections: an editor mounted by itself
// works without this one.
const service = inject(policyServiceKey, null)
</script>

<template>
  <!-- The key reads the policy again: a host whose new user can be root lost automatic. -->
  <PolicySettings v-if="service" :key="host.user" :host="host" :service="service" />
</template>
