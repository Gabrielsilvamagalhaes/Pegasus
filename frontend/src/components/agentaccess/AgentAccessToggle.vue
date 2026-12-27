<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAgentAccessSwitch } from '../../composables/agentaccess/useAgentAccessSwitch'
import { useHostFormSection } from '../../composables/hosts/useHostForm'
import { useFailureText } from '../../composables/useFailureText'
import type { AgentAccessService } from '../../services/agentaccess/agentAccessService'
import type { Host } from '../../types/hosts/host'

const props = defineProps<{ host: Host | null; service: AgentAccessService }>()

const { t } = useI18n()
const textOf = useFailureText()
const { allowed, ready, failure } = useAgentAccessSwitch(
  props.service,
  useHostFormSection(),
  props.host?.id ?? null,
)
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))
</script>

<template>
  <div class="agent-access">
    <label>
      <input
        v-model="allowed"
        type="checkbox"
        name="allow-agent"
        aria-describedby="allow-agent-hint"
        :disabled="!ready"
      />
      {{ t('agentaccess.allow') }}
    </label>
    <p id="allow-agent-hint">{{ t('agentaccess.hint') }}</p>
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
  </div>
</template>

<style scoped>
.agent-access {
  display: grid;
  gap: 4px;
}

label {
  display: flex;
  gap: 8px;
  align-items: center;
}

input {
  width: 16px;
  height: 16px;
  margin: 0;
  accent-color: var(--accent);
}

p {
  margin: 0;
  color: var(--text-muted);
}

.failure {
  color: var(--danger);
  overflow-wrap: anywhere;
}
</style>
