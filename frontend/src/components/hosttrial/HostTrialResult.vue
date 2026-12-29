<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { HostTrialState } from '../../composables/hosttrial/useHostTrial'
import { useFailureText } from '../../composables/useFailureText'
import type { CallFailure } from '../../services/callFailure'
import WindowIcon from '../icons/WindowIcon.vue'

const props = defineProps<{ state: HostTrialState; failure: CallFailure | null }>()

const { t } = useI18n()
const textOf = useFailureText()
const failureText = computed(() => (props.failure ? textOf(props.failure) : ''))
</script>

<template>
  <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
  <p v-else class="result" role="status">
    <template v-if="state === 'trying'">{{ t('hosttrial.trying') }}</template>
    <template v-if="state === 'passed'">
      <WindowIcon name="check" />
      {{ t('hosttrial.passed') }}
    </template>
  </p>
</template>

<style scoped>
.result {
  display: flex;
  gap: 6px;
  align-items: center;
  color: var(--text-muted);
}

.result:empty {
  display: none;
}
</style>
