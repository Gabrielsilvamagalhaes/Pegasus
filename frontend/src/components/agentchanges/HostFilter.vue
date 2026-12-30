<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ChangedHost } from '../../composables/agentchanges/useAgentChanges'
import DropdownField from '../dropdown/DropdownField.vue'

/** Shows the changes of one host, or of every host when the value is empty. */
const props = defineProps<{ hosts: ChangedHost[] }>()
const hostId = defineModel<string>({ required: true })

const { t } = useI18n()
const options = computed(() => [
  { value: '', text: t('agentchanges.everyHost') },
  ...props.hosts.map(({ id, name }) => ({ value: id, text: name })),
])
</script>

<template>
  <div class="host-filter">
    {{ t('agentchanges.host') }}
    <DropdownField
      name="changes-host"
      :label="t('agentchanges.host')"
      :options="options"
      :value="hostId"
      @choose="hostId = $event"
    />
  </div>
</template>

<style scoped>
.host-filter {
  display: flex;
  gap: 10px;
  align-items: center;
  color: var(--text-muted);
}
</style>
