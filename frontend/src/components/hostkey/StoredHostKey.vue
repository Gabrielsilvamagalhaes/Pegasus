<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useStoredHostKey } from '../../composables/hostkey/useStoredHostKey'
import { useFailureText } from '../../composables/useFailureText'
import type { HostKeyService } from '../../services/hostkey/hostKeyService'
import { endpointText } from './endpointText'

const props = defineProps<{ service: HostKeyService; address: string; port: number }>()

const { t } = useI18n()
const textOf = useFailureText()
const { stored, unreadable, busy, failure, forget } = useStoredHostKey(
  props.service,
  () => props,
)
const confirming = ref(false)

const endpoint = computed(() => endpointText(props))
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))

// The confirmation was about the key shown when it was opened.
watch(stored, () => {
  confirming.value = false
})
</script>

<template>
  <section>
    <h2>{{ t('hostkey.settings.title') }}</h2>
    <p v-if="stored === null">{{ t('hostkey.settings.none', { endpoint }) }}</p>
    <template v-if="stored">
      <p>{{ t('hostkey.settings.stored', { endpoint }) }}</p>
      <p class="key">{{ stored.algorithm }} {{ stored.fingerprint }}</p>
    </template>
    <template v-if="stored || unreadable">
      <div v-if="confirming" role="alertdialog" :aria-label="t('hostkey.settings.replace')">
        <p>{{ t('hostkey.settings.question') }}</p>
        <div class="actions">
          <button type="button" name="forget-key" class="danger" :disabled="busy" @click="forget">
            {{ t('hostkey.settings.confirm') }}
          </button>
          <button type="button" name="keep-key" :disabled="busy" @click="confirming = false">
            {{ t('hostkey.settings.keep') }}
          </button>
        </div>
      </div>
      <button v-else type="button" name="replace-key" @click="confirming = true">
        {{ t('hostkey.settings.replace') }}
      </button>
    </template>
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
  </section>
</template>

<style scoped>
section {
  display: grid;
  gap: 8px;
  justify-items: start;
}

.key {
  font-family: var(--font-terminal);
  overflow-wrap: anywhere;
  user-select: text;
}

.actions {
  display: flex;
  gap: 10px;
}
</style>
