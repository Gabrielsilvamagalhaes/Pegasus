<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useHostPolicy } from '../../composables/policy/useHostPolicy'
import { useFailureText } from '../../composables/useFailureText'
import type { PolicyService } from '../../services/policy/policyService'
import type { Host } from '../../types/hosts/host'
import PolicyAllowlistEditor from './PolicyAllowlistEditor.vue'
import PolicyLevelChoice from './PolicyLevelChoice.vue'

const props = defineProps<{ host: Host; service: PolicyService }>()

const { t } = useI18n()
const textOf = useFailureText()
const { saved, typed, ready, failure, chooseLevel, saveAllowlist, restoreAllowlist } =
  useHostPolicy(props.service, props.host.id)
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))
</script>

<template>
  <section>
    <h2>{{ t('policy.title') }}</h2>
    <template v-if="saved">
      <PolicyLevelChoice
        :level="saved.level"
        :can-be-automatic="saved.canBeAutomatic"
        :disabled="!ready"
        @choose="chooseLevel"
      />
      <PolicyAllowlistEditor
        v-if="saved.level === 'allowlist'"
        v-model="typed"
        :disabled="!ready"
        @save="saveAllowlist"
        @restore="restoreAllowlist"
      />
    </template>
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
  </section>
</template>

<style scoped>
section {
  display: grid;
  gap: 12px;
  margin-top: 24px;
  padding-top: 16px;
  border-top: 1px solid var(--border);
}

h2 {
  margin: 0;
  font-size: 16px;
}

.failure {
  margin: 0;
  color: var(--danger);
  overflow-wrap: anywhere;
}
</style>
