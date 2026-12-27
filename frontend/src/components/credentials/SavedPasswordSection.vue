<script setup lang="ts">
import { credentialServiceKey } from '../../services/credentials/credentialService'
import { injectRequired } from '../../services/injectRequired'
import type { Host } from '../../types/hosts/host'
import SavedSecretField from '../secretentry/SavedSecretField.vue'

defineProps<{ host: Host | null }>()

const service = injectRequired(credentialServiceKey)
</script>

<template>
  <SavedSecretField :host="host" :service="service" name="password" texts="credentials.section" />
</template>
