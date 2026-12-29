<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useKeptCommands } from '../../composables/commandhistory/useKeptCommands'
import { useFailureText } from '../../composables/useFailureText'
import type { CommandHistoryService } from '../../services/commandhistory/commandHistoryService'
import type { Host } from '../../types/hosts/host'

const props = defineProps<{ host: Host; service: CommandHistoryService }>()

const { t } = useI18n()
const textOf = useFailureText()
const { count, failure, forget } = useKeptCommands(props.service, props.host.id)
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))
</script>

<template>
  <section>
    <h2>{{ t('commandhistory.title') }}</h2>
    <p>{{ t('commandhistory.hint') }}</p>
    <div class="kept">
      <span class="count" aria-live="polite">{{ t('commandhistory.kept', count) }}</span>
      <button v-if="count" type="button" name="forget-commands" @click="forget">
        {{ t('commandhistory.forget') }}
      </button>
    </div>
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
  </section>
</template>

<style scoped>
section {
  display: grid;
  gap: 8px;
  justify-items: start;
}

p {
  color: var(--text-muted);
}

.kept {
  display: flex;
  gap: 12px;
  align-items: center;
}
</style>
