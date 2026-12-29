<script setup lang="ts">
import { useTemplateRef } from 'vue'
import { useHostFormSection } from '../../composables/hosts/useHostForm'
import { credentialServiceKey } from '../../services/credentials/credentialService'
import { injectRequired } from '../../services/injectRequired'
import type { Host } from '../../types/hosts/host'
import SavedSecretField from '../secretentry/SavedSecretField.vue'

defineProps<{ host: Host | null }>()

const service = injectRequired(credentialServiceKey)
const field = useTemplateRef('field')
useHostFormSection().describeLogin(() => ({ password: field.value?.typedSecret() ?? '' }))
</script>

<template>
  <SavedSecretField
    ref="field"
    :host="host"
    :service="service"
    name="password"
    texts="credentials.section"
  />
</template>
