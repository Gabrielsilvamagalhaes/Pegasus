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
      <span class="text">
        <strong>{{ t('agentaccess.allow') }}</strong>
        <span id="allow-agent-hint">{{ t('agentaccess.hint') }}</span>
      </span>
      <input
        v-model="allowed"
        type="checkbox"
        name="allow-agent"
        aria-describedby="allow-agent-hint"
        :disabled="!ready"
      />
    </label>
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
  </div>
</template>

<style scoped>
.agent-access {
  display: grid;
  gap: 6px;
}

label {
  display: flex;
  gap: 16px;
  align-items: center;
  justify-content: space-between;
  padding: 11px 16px 11px 14px;
  border: 1px solid var(--field-border);
  border-radius: 10px;
  background: var(--surface-selected);
}

.text {
  display: grid;
  gap: 2px;
  color: var(--text-muted);
}

strong {
  color: var(--text);
  font-size: 15px;
}

input {
  width: 20px;
  height: 20px;
}
</style>
