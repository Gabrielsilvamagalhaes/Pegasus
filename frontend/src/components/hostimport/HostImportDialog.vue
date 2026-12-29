<script setup lang="ts">
import { computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useHostImport } from '../../composables/hostimport/useHostImport'
import { useFailureText } from '../../composables/useFailureText'
import { hostImportServiceKey } from '../../services/hostimport/hostImportService'
import { injectRequired } from '../../services/injectRequired'
import WindowDialog from '../window/WindowDialog.vue'
import ImportableHostRow from './ImportableHostRow.vue'

/** Shows the hosts of the SSH config and saves the ones the user picks. */
const emit = defineEmits<{ imported: [] }>()
const isOpen = defineModel<boolean>('open', { required: true })

const { t } = useI18n()
const textOf = useFailureText()
const { offer, picked, busy, failure, allPicked, read, toggle, toggleAll, save } = useHostImport(
  injectRequired(hostImportServiceKey),
)
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))
const hosts = computed(() => offer.value?.hosts ?? [])

// The file may have changed since the last time.
watch(isOpen, (open) => {
  if (open) void read()
})

async function onImportSubmit(): Promise<void> {
  if (!(await save())) return
  isOpen.value = false
  emit('imported')
}
</script>

<template>
  <WindowDialog v-model:open="isOpen" :title="t('hostimport.title')">
    <form v-if="isOpen" @submit.prevent="onImportSubmit">
      <template v-if="offer">
        <p v-if="!hosts.length">{{ t('hostimport.empty', { path: offer.path }) }}</p>
        <template v-else>
          <p>{{ t('hostimport.explanation', { path: offer.path }) }}</p>
          <button type="button" class="small" name="pick-all-imports" @click="toggleAll">
            {{ t(allPicked ? 'hostimport.pickNone' : 'hostimport.pickAll') }}
          </button>
          <ul>
            <ImportableHostRow
              v-for="host in hosts"
              :key="host.name"
              :host="host"
              :picked="picked.has(host.name)"
              @toggle="toggle(host.name)"
            />
          </ul>
        </template>
      </template>
      <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
      <div class="actions">
        <button type="button" name="cancel-import" @click="isOpen = false">
          {{ t('hostimport.cancel') }}
        </button>
        <button type="submit" class="primary" name="import-hosts" :disabled="busy || !picked.size">
          {{ t('hostimport.submit', picked.size) }}
        </button>
      </div>
    </form>
  </WindowDialog>
</template>

<style scoped>
form {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 12px;
  justify-items: start;
}

ul {
  width: 100%;
  max-height: 45vh;
  padding: 0;
  overflow-y: auto;
  border-block: 1px solid var(--border);
  list-style: none;
}

.actions {
  display: flex;
  gap: 10px;
  justify-self: end;
}
</style>
