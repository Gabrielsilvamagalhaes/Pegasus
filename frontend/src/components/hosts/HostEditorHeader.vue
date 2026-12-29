<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { HostTrial } from '../../composables/hosttrial/useHostTrial'
import type { Host } from '../../types/hosts/host'
import HostTrialResult from '../hosttrial/HostTrialResult.vue'

const props = defineProps<{
  host: Host | null
  /** The form that Save submits. */
  formId: string
  saving: boolean
  touched: boolean
  failure: string
  trial: HostTrial
}>()
const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()
const { state: trialState, failure: trialFailure, start } = props.trial
const isBusy = computed(() => props.saving || trialState.value === 'trying')
const title = computed(() =>
  props.host ? t('hosts.form.editTitle', { name: props.host.name }) : t('hosts.form.newTitle'),
)
const saveText = computed(() => t(props.host ? 'hosts.form.save' : 'hosts.form.saveNew'))
</script>

<template>
  <header>
    <div class="row">
      <h1>{{ title }}</h1>
      <span v-if="touched" class="unsaved" role="status">{{ t('hosts.form.unsaved') }}</span>
      <button type="button" class="quiet" name="close" :disabled="saving" @click="emit('close')">
        {{ t('hosts.form.cancel') }}
      </button>
      <button type="button" name="test-connection" :disabled="isBusy" @click="start">
        {{ t('hosttrial.start') }}
      </button>
      <button type="submit" class="primary" name="save-host" :form="formId" :disabled="saving">
        {{ saveText }}
      </button>
    </div>
    <p v-if="failure" class="failure" role="alert">{{ failure }}</p>
    <HostTrialResult v-if="trialState !== 'untried'" :state="trialState" :failure="trialFailure" />
  </header>
</template>

<style scoped>
/* Save stays in reach, and so does why it failed. */
header {
  position: sticky;
  z-index: 1;
  top: 0;
  display: grid;
  gap: 6px;
  padding: 10px 18px;
  border-bottom: 1px solid var(--border);
  background: var(--surface);
}

.row {
  display: flex;
  gap: 10px;
  align-items: center;
}

h1 {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  font-size: 18px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.unsaved {
  color: var(--text-muted);
}

@media (max-width: 560px) {
  header {
    padding: 8px 14px;
  }

  .unsaved {
    display: none;
  }
}
</style>
