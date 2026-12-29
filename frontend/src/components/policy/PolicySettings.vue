<script setup lang="ts">
import { computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useHostFormSection } from '../../composables/hosts/useHostForm'
import { useAutoModeConsent } from '../../composables/policy/useAutoModeConsent'
import { useHostPolicy } from '../../composables/policy/useHostPolicy'
import { useFailureText } from '../../composables/useFailureText'
import type { PolicyService } from '../../services/policy/policyService'
import type { Host } from '../../types/hosts/host'
import AutoModeDialog from './AutoModeDialog.vue'
import PolicyAllowlistEditor from './PolicyAllowlistEditor.vue'
import PolicyLevelChoice from './PolicyLevelChoice.vue'

const props = defineProps<{ host: Host; service: PolicyService }>()

const { t } = useI18n()
const textOf = useFailureText()
const { saved, level, typed, ready, failure, refresh, restoreAllowlist } = useHostPolicy(
  props.service,
  useHostFormSection(),
  props.host.id,
)
const { picked, isAsking, accept } = useAutoModeConsent(level)
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))

// A host whose new user can be root lost automatic, and with any other login it lost
// the lines of the user (issue #15).
watch(() => JSON.stringify([props.host.user, props.host.address, props.host.port]), refresh)
</script>

<template>
  <section :aria-label="t('policy.title')">
    <template v-if="saved">
      <PolicyLevelChoice
        v-model="picked"
        :can-be-automatic="saved.canBeAutomatic"
        :disabled="!ready"
      />
      <PolicyAllowlistEditor
        v-if="picked === 'allowlist'"
        v-model="typed"
        :disabled="!ready"
        @restore="restoreAllowlist"
      />
      <AutoModeDialog
        v-model:open="isAsking"
        starts="onSave"
        :host-name="host.name"
        @accept="accept"
      />
    </template>
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
  </section>
</template>

<style scoped>
section {
  display: grid;
  gap: 18px;
}
</style>
