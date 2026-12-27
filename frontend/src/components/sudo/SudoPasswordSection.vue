<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { injectRequired } from '../../services/injectRequired'
import { sudoServiceKey } from '../../services/sudo/sudoService'
import type { Host } from '../../types/hosts/host'
import SavedSecretField from '../secretentry/SavedSecretField.vue'

const props = defineProps<{ host: Host | null }>()

const { t } = useI18n()
const service = injectRequired(sudoServiceKey)
// sudo asks root for nothing, and no command of root is asked about as sudo.
const isRoot = computed(() => props.host?.user === 'root')
</script>

<template>
  <p v-if="isRoot">{{ t('sudo.section.root') }}</p>
  <SavedSecretField
    v-else
    :host="host"
    :service="service"
    name="sudo-password"
    texts="sudo.section"
  >
    <p>{{ t('sudo.section.risk') }}</p>
    <p>{{ t('sudo.section.unseen') }}</p>
  </SavedSecretField>
</template>

<style scoped>
p {
  margin: 0;
  color: var(--text-muted);
}
</style>
