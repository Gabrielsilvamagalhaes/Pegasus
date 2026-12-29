<script setup lang="ts">
import { ref, shallowRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFailureText } from '../../composables/useFailureText'
import type { AgentChangesService } from '../../services/agentchanges/agentChangesService'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import WindowDialog from '../window/WindowDialog.vue'

/** Asks before the earlier versions are deleted. */
const props = defineProps<{ service: AgentChangesService; count: number }>()
const isOpen = defineModel<boolean>('open', { required: true })

const { t } = useI18n()
const textOf = useFailureText()
const isBusy = ref(false)
const failure = shallowRef<CallFailure | null>(null)
watch(isOpen, () => {
  failure.value = null
})

async function onDeleteClick(): Promise<void> {
  isBusy.value = true
  try {
    await props.service.deleteAll()
    isOpen.value = false
  } catch (error) {
    failure.value = readCallFailure(error)
  } finally {
    isBusy.value = false
  }
}
</script>

<template>
  <WindowDialog v-model:open="isOpen" :title="t('agentchanges.delete.title')">
    <p>{{ t('agentchanges.delete.text', count) }}</p>
    <p v-if="failure" class="failure" role="alert">{{ textOf(failure) }}</p>
    <div class="actions">
      <button type="button" name="keep-versions" @click="isOpen = false">
        {{ t('agentchanges.delete.cancel') }}
      </button>
      <button
        type="button"
        class="danger"
        name="delete-versions"
        :disabled="isBusy"
        @click="onDeleteClick"
      >
        {{ t('agentchanges.delete.confirm') }}
      </button>
    </div>
  </WindowDialog>
</template>

<style scoped>
.actions {
  display: flex;
  gap: 10px;
  justify-content: flex-end;
}
</style>
