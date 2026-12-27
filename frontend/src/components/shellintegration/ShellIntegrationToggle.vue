<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useShellIntegrationSwitch } from '../../composables/shellintegration/useShellIntegrationSwitch'
import { useFailureText } from '../../composables/useFailureText'
import type { ShellIntegrationService } from '../../services/shellintegration/shellIntegrationService'
import type { Host } from '../../types/hosts/host'

const props = defineProps<{ host: Host; service: ShellIntegrationService }>()

const { t } = useI18n()
const textOf = useFailureText()
const { isOn, ready, failure, change } = useShellIntegrationSwitch(props.service, props.host.id)
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))

async function onIntegrationChange({ target }: Event): Promise<void> {
  if (!(target instanceof HTMLInputElement)) return
  await change(target.checked)
  // The element changed by itself, and a change that failed did not.
  target.checked = isOn.value
}
</script>

<template>
  <section>
    <h2>{{ t('shellintegration.title') }}</h2>
    <label>
      <input
        type="checkbox"
        name="shell-integration"
        aria-describedby="shell-integration-hint"
        :checked="isOn"
        :disabled="!ready"
        @change="onIntegrationChange"
      />
      {{ t('shellintegration.switch') }}
    </label>
    <p id="shell-integration-hint">{{ t('shellintegration.hint') }}</p>
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
  </section>
</template>

<style scoped>
section {
  display: grid;
  gap: 8px;
  margin-top: 24px;
  padding-top: 16px;
  border-top: 1px solid var(--border);
}

h2 {
  margin: 0;
  font-size: 16px;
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
