<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFailureText } from '../../composables/useFailureText'
import type { CallFailure } from '../../services/callFailure'

/** A view that is only read: what is in it in one sentence, then the rows. */
const props = defineProps<{ summary: string; failure: CallFailure | null }>()
defineSlots<{ default(): unknown }>()

const { t } = useI18n()
const textOf = useFailureText()
const failureText = computed(() => (props.failure ? textOf(props.failure) : ''))
</script>

<template>
  <div class="list">
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
    <template v-else>
      <p role="status">{{ summary || t('docker.reading') }}</p>
      <slot v-if="summary" />
    </template>
  </div>
</template>

<style scoped src="./dockerList.css"></style>
<style scoped>
.list > .failure {
  color: var(--danger);
}
</style>
