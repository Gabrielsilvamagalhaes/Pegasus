<script setup lang="ts">
import { inject } from 'vue'
import { policyServiceKey } from '../../services/policy/policyService'
import type { Host } from '../../types/hosts/host'
import PolicySettings from './PolicySettings.vue'

defineProps<{ host: Host | null }>()

// Optional, as in the other settings sections: an editor mounted by itself
// works without this one.
const service = inject(policyServiceKey, null)
</script>

<template>
  <!-- A host has a policy once it is saved. -->
  <PolicySettings v-if="service && host" :host="host" :service="service" />
</template>
