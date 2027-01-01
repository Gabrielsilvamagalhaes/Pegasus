<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { DatabaseFields } from '../../composables/database/useDatabaseForm'
import { useHostStore } from '../../stores/hosts/useHostStore'

/** What agents may do with the connection. `fields` is edited in place. */
const props = defineProps<{ fields: DatabaseFields }>()

const { t } = useI18n()
const hosts = useHostStore()
const inputs = props.fields
const isDirect = computed(() => inputs.reach === 'direct')
/** When the agent asks, which the server of the connection decides, or the user below. */
const askingText = computed(() => {
  if (isDirect.value) return inputs.agentReadsFreely ? '' : t('database.agent.asks')
  const server = hosts.hosts.find(({ id }) => id === inputs.hostId)?.name
  return t('database.agent.asksUnless', { server: server ?? t('database.agent.itsServer') })
})
const hint = computed(() =>
  [t('database.agent.reads'), askingText.value, t('database.agent.noPassword')]
    .filter(Boolean)
    .join(' '),
)
</script>

<template>
  <label>
    <input v-model="inputs.agentAllowed" type="checkbox" name="allow-agent" />
    <span>
      {{ t('agentaccess.allow') }}
      <small data-field="agent-hint">{{ hint }}</small>
    </span>
  </label>
  <label v-if="inputs.agentAllowed && isDirect" class="nested">
    <input v-model="inputs.agentReadsFreely" type="checkbox" name="agent-reads-freely" />
    <span>
      {{ t('database.agent.freely') }}
      <small>{{ t('database.agent.freelyHint') }}</small>
    </span>
  </label>
</template>

<style scoped>
label {
  display: flex;
  gap: 10px;
  align-items: flex-start;
}

.nested {
  padding-left: 26px;
}

input {
  margin-top: 1px;
}

small {
  display: block;
  color: var(--text-muted);
  font-size: inherit;
}
</style>
