<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFailureText } from '../../composables/useFailureText'
import type { CallFailure } from '../../services/callFailure'

const props = defineProps<{ connecting: boolean; failure: CallFailure | null }>()

const { t } = useI18n()
const textOf = useFailureText()
const failureText = computed(() => (props.failure ? textOf(props.failure) : ''))
const label = computed(() =>
  t(props.connecting ? 'reconnect.overlay.connecting' : 'reconnect.overlay.submit'),
)
</script>

<template>
  <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
  <button type="submit" name="reconnect" :disabled="connecting">{{ label }}</button>
</template>
