<script setup lang="ts">
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFailureText } from '../../composables/useFailureText'
import { dictationPreferencesStorageKey } from '../../services/dictation/dictationPreferencesStorage'
import type { DictationService } from '../../services/dictation/dictationService'
import { useDictationPreferencesStore } from '../../stores/dictation/useDictationPreferencesStore'
import { useSpeechModelsStore } from '../../stores/dictation/useSpeechModelsStore'
import WindowIcon from '../icons/WindowIcon.vue'
import DictationChoices from './DictationChoices.vue'
import SpeechModelRow from './SpeechModelRow.vue'

/** Gets the model for dictation, which does not come with Pegasus, and sets it up. */
const props = defineProps<{ service: DictationService }>()

const { t } = useI18n()
const textOf = useFailureText()
useDictationPreferencesStore().keepIn(inject(dictationPreferencesStorageKey, null))
const { state, inUse, failure, ...models } = useSpeechModelsStore().modelsOf(props.service)
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))
const isSlow = computed(() => state.value?.hasGraphicsCard === false)
</script>

<template>
  <section v-if="state">
    <div class="heading">
      <h2>{{ t('dictation.title') }}</h2>
      <p>{{ t('dictation.about') }}</p>
    </div>
    <p v-if="!state.isInstalled">{{ t('dictation.notInstalled') }}</p>
    <template v-else>
      <div v-if="isSlow && !inUse" class="slow">
        <WindowIcon name="warning" :size="18" />
        <div>
          <strong>{{ t('dictation.slow.title') }}</strong>
          <p>{{ t('dictation.slow.text') }}</p>
        </div>
      </div>
      <div class="models">
        <h3>{{ t('dictation.models.title') }}</h3>
        <ul>
          <SpeechModelRow
            v-for="model in state.models"
            :key="model.id"
            :model="model"
            :is-slow="isSlow"
            @download="models.download(model.id)"
            @cancel="models.cancelDownload(model.id)"
            @remove="models.remove(model.id)"
            @use="models.use(model.id)"
          />
        </ul>
      </div>
      <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
      <DictationChoices v-if="inUse" :languages="state.languages" />
    </template>
  </section>
</template>

<style scoped>
.heading {
  display: grid;
  gap: 4px;
}

.heading p {
  color: var(--text-muted);
}

.slow {
  display: flex;
  gap: 10px;
  align-items: flex-start;
  padding: 11px 12px;
  border: 1px solid var(--agent);
  border-radius: var(--radius);
  background: var(--surface-approval);
}

.slow svg {
  color: var(--agent);
}

.slow strong {
  font-weight: 600;
}

.slow p {
  color: var(--text-approval);
}

.models {
  display: grid;
  gap: 8px;
}

h3 {
  margin: 0;
  color: var(--text-muted);
  font: 600 13px / 1.4 var(--font-ui);
}

ul {
  display: grid;
  padding: 0;
  border: 1px solid var(--border);
  border-radius: 10px;
  list-style: none;
}

ul > :deep(li + li) {
  border-top: 1px solid var(--border);
}
</style>
