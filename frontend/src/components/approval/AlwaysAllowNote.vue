<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFailureText } from '../../composables/useFailureText'
import type { CallFailure } from '../../services/callFailure'

defineProps<{
  hostName: string
  noAlways: CallFailure | null
  /** Whether the same command can do something else later. */
  mayVary: boolean
}>()

const { t } = useI18n()
const textOf = useFailureText()
const isOpen = ref(false)
</script>

<template>
  <div class="note">
    <p v-if="noAlways">{{ t('approval.always.unavailable', { reason: textOf(noAlways) }) }}</p>
    <template v-else>
      <p class="unlisted">{{ t('approval.always.unlisted', { host: hostName }) }}</p>
      <p v-if="mayVary" class="varies">{{ t('approval.always.varies') }}</p>
      <p>
        {{ t('approval.always.effect') }} <strong>{{ t('approval.always.caution') }}</strong>
        {{ ' ' }}
        <button
          type="button"
          class="link"
          name="always-details"
          :aria-expanded="isOpen"
          @click="isOpen = !isOpen"
        >
          {{ t(isOpen ? 'approval.always.showLess' : 'approval.always.whatItAllows') }}
        </button>
      </p>
      <p v-if="isOpen">{{ t('approval.always.details', { host: hostName }) }}</p>
    </template>
  </div>
</template>

<style scoped>
.note {
  display: grid;
  gap: 8px;
  align-content: start;
  color: var(--text-muted);
  font-size: 12px;
}

.unlisted,
strong {
  color: var(--text);
}
</style>
