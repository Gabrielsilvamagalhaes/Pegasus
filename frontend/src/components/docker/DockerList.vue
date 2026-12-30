<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFailureText } from '../../composables/useFailureText'
import type { CallFailure } from '../../services/callFailure'

/** A view of Docker: what is in it in one sentence, what to do with all of it, then the rows. */
const props = defineProps<{ summary: string; failure: CallFailure | null }>()
defineSlots<{ default(): unknown; action?(): unknown }>()

const { t } = useI18n()
const textOf = useFailureText()
const failureText = computed(() => (props.failure ? textOf(props.failure) : ''))
</script>

<template>
  <div class="list">
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
    <template v-else>
      <div class="top">
        <p role="status">{{ summary || t('docker.reading') }}</p>
        <slot name="action" />
      </div>
      <slot v-if="summary" />
    </template>
  </div>
</template>

<style scoped src="./dockerList.css"></style>
<style scoped>
.top {
  display: flex;
  gap: 10px;
  align-items: center;
  padding: 0 2px;
}

.top > p {
  flex: 1;
  min-width: 0;
  color: var(--text-muted);
}

.list > .failure {
  color: var(--danger);
}
</style>
