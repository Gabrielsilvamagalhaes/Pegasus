<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { ChangedHost } from '../../composables/agentchanges/useAgentChanges'

/** Shows the changes of one host, or of every host when the value is empty. */
defineProps<{ hosts: ChangedHost[] }>()
const hostId = defineModel<string>({ required: true })

const { t } = useI18n()
</script>

<template>
  <label>
    {{ t('agentchanges.host') }}
    <select v-model="hostId" name="changes-host">
      <option value="">{{ t('agentchanges.everyHost') }}</option>
      <option v-for="host in hosts" :key="host.id" :value="host.id">{{ host.name }}</option>
    </select>
  </label>
</template>

<style scoped>
label {
  display: flex;
  gap: 10px;
  align-items: center;
  color: var(--text-muted);
}
</style>
