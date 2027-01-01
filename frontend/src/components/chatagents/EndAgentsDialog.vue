<script setup lang="ts">
import { computed, onMounted, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAgentNames } from '../../composables/chatagents/useAgentNames'
import type { ChatAgentNumber } from '../../types/chatagents/chatAgent'
import DialogBody from '../window/DialogBody.vue'

/** Asks before the agents of an earlier chat take the place of some that still work. */
const props = defineProps<{ working: readonly ChatAgentNumber[] }>()
const emit = defineEmits<{ keep: []; confirm: [] }>()

const { t } = useI18n()
const namesOf = useAgentNames()
const dialog = useTemplateRef<HTMLDialogElement>('dialog')
const named = computed(() => ({ names: namesOf(props.working) }))
onMounted(() => dialog.value?.showModal())
</script>

<template>
  <dialog ref="dialog" data-glass="over" aria-labelledby="end-agents-title" @close="emit('keep')">
    <DialogBody>
      <h2 id="end-agents-title">{{ t('chatagents.returning.title', named, working.length) }}</h2>
      <p>{{ t('chatagents.returning.text', named, working.length) }}</p>
      <div class="actions">
        <button type="button" name="keep-agents" autofocus @click="emit('keep')">
          {{ t('chatagents.returning.keep') }}
        </button>
        <button type="button" class="primary" name="confirm-end-agents" @click="emit('confirm')">
          {{ t('chatagents.returning.confirm') }}
        </button>
      </div>
    </DialogBody>
  </dialog>
</template>

<style scoped>
.actions {
  display: flex;
  gap: 10px;
  justify-content: flex-end;
}
</style>
